// Copyright 2026 The Gosmopolitan Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"bytes"
	"cmd/internal/objabi"
	"cmd/internal/sys"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"os"
	"sort"
	"strings"
)

const (
	apePESymbolName = "ape_pe"
	apePEEntryName  = "runtime.rt0_cosmo_windows_amd64"
	apePEAlign      = 0x1000
	apePEHeaderSize = 0x2000
	apePEReserve    = 0x10000
	apePEImageBase  = 0x400000

	apePEMachineAMD64 = 0x8664
	apePEMachineARM64 = 0xAA64

	elfSectionSymtab = 2
	elfSectionStrtab = 3
)

type peTargetConfig struct {
	Arch    sys.ArchFamily
	Machine uint16
}

type embeddedPEBuilder struct {
	ctxt               *Link
	cfg                peTargetConfig
	elfData            []byte
	placeholder        elfSymbolInfo
	placeholderSection elfSectionInfo
	fileOffset         uint64
	imageBase          uint64
	entryRVA           uint32
	sections           []embeddedPESection
	dataDirs           [16]pe.DataDirectory
	importData         []byte
	importDLLs         []embeddedImportDLL
	headRVA            uint32
}

type embeddedPESection struct {
	name             string
	virtualSize      uint32
	virtualAddress   uint32
	sizeOfRawData    uint32
	pointerToRawData uint32
	characteristics  uint32
	sourceVaddr      uint64
	sourceOffset     uint64
	sourceSize       uint32
}

type embeddedSectionRange struct {
	startVaddr uint64
	startFile  uint64
	memSize    uint64
	fileSize   uint64
}

type embeddedImportDLL struct {
	name  string
	funcs []embeddedImportFunc
}

type embeddedImportFunc struct {
	name  string
	value uint64
}

type embeddedImportLayout struct {
	nameRVA uint32
	iltRVA  uint32
	iatRVA  uint32
}

type embeddedRelocSection struct {
	name string
	syms []sym.LoaderSym
}

func peTargetConfigForArch(arch sys.ArchFamily) (peTargetConfig, bool) {
	switch arch {
	case sys.AMD64:
		return peTargetConfig{Arch: arch, Machine: apePEMachineAMD64}, true
	case sys.ARM64:
		return peTargetConfig{Arch: arch, Machine: apePEMachineARM64}, true
	default:
		return peTargetConfig{}, false
	}
}

func (ctxt *Link) cosmoSupportsEmbeddedPE() bool {
	if ctxt.HeadType != objabi.Hcosmo {
		return false
	}
	cfg, ok := peTargetConfigForArch(ctxt.Arch.Family)
	return ok && cfg.Arch == sys.AMD64
}

func (ctxt *Link) ensurePortableExecutablePlaceholder() {
	if ctxt.HeadType != objabi.Hcosmo {
		return
	}
	cfg, ok := peTargetConfigForArch(ctxt.Arch.Family)
	if !ok || cfg.Arch != sys.AMD64 {
		return
	}
	sb := ctxt.loader.CreateSymForUpdate(apePESymbolName, 0)
	sb.SetType(sym.SRODATA)
	sb.SetAlign(apePEAlign)
	sb.SetSize(apePEReserve)
	sb.SetData(make([]byte, apePEReserve))
	sb.SetLocal(false)
	if s := ctxt.loader.Lookup(apePEEntryName, 0); s != 0 {
		ctxt.loader.SetAttrReachable(s, true)
	} else if s := ctxt.loader.Lookup(apePEEntryName, abiInternalVer); s != 0 {
		ctxt.loader.SetAttrReachable(s, true)
	} else if s := ctxt.loader.Lookup("_rt0_amd64_cosmo_windows", 0); s != 0 {
		ctxt.loader.SetAttrReachable(s, true)
	} else if s := ctxt.loader.Lookup("_rt0_amd64_cosmo_windows", abiInternalVer); s != 0 {
		ctxt.loader.SetAttrReachable(s, true)
	}
}

func (ctxt *Link) initCosmoPELayout() {
	if ctxt.HeadType != objabi.Hcosmo {
		return
	}
	if *FlagRound == -1 {
		*FlagRound = apePEAlign
	}
	if HEADR == 0 {
		HEADR = apePEAlign
	}
	if *FlagTextAddr == -1 {
		*FlagTextAddr = Rnd(apePEImageBase, *FlagRound) + int64(HEADR)
	}
}

func buildEmbeddedPE(ctxt *Link, cfg peTargetConfig, elfData []byte) ([]byte, error) {
	builder := embeddedPEBuilder{
		ctxt:    ctxt,
		cfg:     cfg,
		elfData: elfData,
	}
	if err := builder.init(); err != nil {
		return nil, err
	}
	return builder.build()
}

func (b *embeddedPEBuilder) init() error {
	peSym, ok, err := locateELFSymbol(b.elfData, apePESymbolName)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("missing %s placeholder symbol", apePESymbolName)
	}
	sect, err := pePlaceholderSection(b.elfData, peSym.section)
	if err != nil {
		return err
	}
	if peSym.value < sect.addr {
		return fmt.Errorf("%s address precedes containing section", apePESymbolName)
	}
	fileOff := sect.offset + (peSym.value - sect.addr)
	if fileOff > uint64(len(b.elfData)) || uint64(len(b.elfData))-fileOff < apePEReserve {
		return fmt.Errorf("%s placeholder range overflows ELF image", apePESymbolName)
	}

	b.placeholder = peSym
	b.placeholderSection = sect
	b.fileOffset = fileOff
	b.imageBase = b.deriveImageBase()
	b.headRVA = uint32(b.placeholderSection.addr - b.imageBase)
	b.entryRVA = b.computeEntryRVA()
	if err := b.addImportSection(); err != nil {
		return err
	}
	b.sections = b.defaultSections()
	if err := b.normalizeSectionRelocs(); err != nil {
		return err
	}
	return nil
}

func (b *embeddedPEBuilder) computeEntryRVA() uint32 {
	return uint32(b.computeEntryValue() - b.imageBase)
}

func (b *embeddedPEBuilder) computeEntryValue() uint64 {
	if b.ctxt.HeadType == objabi.Hcosmo {
		if s := b.ctxt.loader.Lookup(apePEEntryName, 0); s != 0 {
			if v := b.ctxt.loader.SymValue(s); v != 0 {
				return uint64(v)
			}
		}
		if s := b.ctxt.loader.Lookup(apePEEntryName, abiInternalVer); s != 0 {
			if v := b.ctxt.loader.SymValue(s); v != 0 {
				return uint64(v)
			}
		}
		if s := b.ctxt.loader.Lookup("_rt0_amd64_cosmo_windows", 0); s != 0 {
			if v := b.ctxt.loader.SymValue(s); v != 0 {
				return uint64(v)
			}
		}
		if s := b.ctxt.loader.Lookup("_rt0_amd64_cosmo_windows", abiInternalVer); s != 0 {
			if v := b.ctxt.loader.SymValue(s); v != 0 {
				return uint64(v)
			}
		}
	}
	return uint64(Entryvalue(b.ctxt))
}

func (b *embeddedPEBuilder) deriveImageBase() uint64 {
	if b.ctxt.HeadType == objabi.Hcosmo {
		return apePEImageBase
	}
	candidates := []uint64{}
	add := func(seg *sym.Segment) {
		if seg == nil || seg.Filelen == 0 || seg.Vaddr < seg.Fileoff {
			return
		}
		candidates = append(candidates, seg.Vaddr-seg.Fileoff)
	}
	add(&Segtext)
	add(&Segrodata)
	add(&Segpdata)
	add(&Segxdata)
	add(&Segdata)
	if b.placeholder.value >= b.fileOffset {
		candidates = append(candidates, b.placeholder.value-b.fileOffset)
	}
	if len(candidates) == 0 {
		base := uint64(*FlagTextAddr)
		base &^= uint64(65536 - 1)
		return base
	}
	base := candidates[0]
	for _, cand := range candidates[1:] {
		if cand < base {
			base = cand
		}
	}
	base &^= uint64(65536 - 1)
	return base
}

func (b *embeddedPEBuilder) defaultSections() []embeddedPESection {
	var bases []embeddedPESection
	appendRange := func(name string, rng embeddedSectionRange, ch uint32) {
		bases = append(bases, embeddedPESection{
			name:            name,
			virtualSize:     uint32(rng.memSize),
			characteristics: ch,
			sourceVaddr:     rng.startVaddr,
			sourceOffset:    rng.startFile,
			sourceSize:      uint32(rng.fileSize),
		})
	}
	add := func(name string, seg *sym.Segment, ch uint32) {
		if seg == nil || seg.Filelen == 0 {
			return
		}
		rng := peSectionRange(seg)
		if rng.memSize == 0 || rng.startVaddr < b.imageBase {
			return
		}
		placeholderStart := b.placeholder.value
		placeholderEnd := placeholderStart + apePEReserve
		rngEnd := rng.startVaddr + rng.memSize
		if rng.startVaddr < placeholderEnd && placeholderStart < rngEnd {
			if rng.startVaddr < placeholderStart {
				beforeMem := placeholderStart - rng.startVaddr
				beforeFile := beforeMem
				if beforeFile > rng.fileSize {
					beforeFile = rng.fileSize
				}
				appendRange(name, embeddedSectionRange{
					startVaddr: rng.startVaddr,
					startFile:  rng.startFile,
					memSize:    beforeMem,
					fileSize:   beforeFile,
				}, ch)
			}
			if placeholderEnd < rngEnd {
				afterDelta := placeholderEnd - rng.startVaddr
				afterFileDelta := afterDelta
				if afterFileDelta > rng.fileSize {
					afterFileDelta = rng.fileSize
				}
				appendRange(name, embeddedSectionRange{
					startVaddr: placeholderEnd,
					startFile:  rng.startFile + afterFileDelta,
					memSize:    rngEnd - placeholderEnd,
					fileSize:   rng.fileSize - afterFileDelta,
				}, ch)
			}
			return
		}
		appendRange(name, rng, ch)
	}
	add(".text", &Segtext, pe.IMAGE_SCN_CNT_CODE|pe.IMAGE_SCN_MEM_EXECUTE|pe.IMAGE_SCN_MEM_READ)
	add(".rdata", &Segrodata, pe.IMAGE_SCN_CNT_INITIALIZED_DATA|pe.IMAGE_SCN_MEM_READ)
	add(".rdata", &Segrelrodata, pe.IMAGE_SCN_CNT_INITIALIZED_DATA|pe.IMAGE_SCN_MEM_READ)
	add(".data", &Segdata, pe.IMAGE_SCN_CNT_INITIALIZED_DATA|pe.IMAGE_SCN_MEM_READ|pe.IMAGE_SCN_MEM_WRITE)
	if len(b.importData) != 0 {
		bases = append(bases, embeddedPESection{
			name:            ".idata",
			virtualSize:     apePEReserve,
			characteristics: pe.IMAGE_SCN_CNT_INITIALIZED_DATA | pe.IMAGE_SCN_MEM_READ | pe.IMAGE_SCN_MEM_WRITE,
			sourceVaddr:     b.placeholder.value,
			sourceOffset:    uint64(apeAlign32(uint32(b.fileOffset)+b.currentHeaderSize(), apePEAlign)),
			sourceSize:      uint32(len(b.importData)),
		})
	}
	if Segpdata.Filelen > 0 {
		add(".pdata", &Segpdata, pe.IMAGE_SCN_CNT_INITIALIZED_DATA|pe.IMAGE_SCN_MEM_READ)
	}
	if Segxdata.Filelen > 0 {
		add(".xdata", &Segxdata, pe.IMAGE_SCN_CNT_INITIALIZED_DATA|pe.IMAGE_SCN_MEM_READ)
	}
	sort.SliceStable(bases, func(i, j int) bool {
		return bases[i].sourceVaddr < bases[j].sourceVaddr
	})
	return b.finalizeAdjacentSections(bases)
}

func peSectionRange(seg *sym.Segment) embeddedSectionRange {
	if seg == nil || seg.Filelen == 0 {
		return embeddedSectionRange{}
	}
	startVaddr := seg.Vaddr
	if len(seg.Sections) != 0 {
		startVaddr = seg.Sections[0].Vaddr
	}
	if startVaddr < seg.Vaddr {
		return embeddedSectionRange{}
	}
	delta := startVaddr - seg.Vaddr
	if delta > seg.Length || delta > seg.Filelen {
		return embeddedSectionRange{}
	}
	return embeddedSectionRange{
		startVaddr: startVaddr,
		startFile:  seg.Fileoff + delta,
		memSize:    seg.Length - delta,
		fileSize:   seg.Filelen - delta,
	}
}

func (b *embeddedPEBuilder) addImportSection() error {
	b.importDLLs = b.collectImports()
	if len(b.importDLLs) == 0 {
		return nil
	}
	payload, _, err := buildEmbeddedImportPayload(0, b.importDLLs, nil)
	if err != nil {
		return err
	}
	b.importData = payload
	return nil
}

func (b *embeddedPEBuilder) finalizeAdjacentSections(in []embeddedPESection) []embeddedPESection {
	if len(in) == 0 {
		return nil
	}
	out := make([]embeddedPESection, len(in))
	copy(out, in)
	va := uint32(apePEHeaderSize)
	for i := range out {
		if target, ok := b.preservedSectionRVA(out[i]); ok && target > va {
			va = target
		}
		out[i].virtualAddress = va
		out[i].pointerToRawData = uint32(out[i].sourceOffset)
		out[i].sizeOfRawData = apeAlign32(out[i].sourceSize, apePEAlign)
		va += apeAlign32(out[i].virtualSize, apePEAlign)
	}
	if idx := b.findSection(out, ".idata"); idx >= 0 {
		layouts := b.computeImportLayouts(out)
		data, dir, err := buildEmbeddedImportPayload(out[idx].virtualAddress, b.importDLLs, layouts)
		if err == nil {
			out[idx].sizeOfRawData = apeAlign32(uint32(len(data)), apePEAlign)
			out[idx].sourceOffset = uint64(apeAlign32(uint32(b.fileOffset)+b.currentHeaderSize(), apePEAlign))
			out[idx].sourceSize = uint32(len(data))
			b.importData = data
			b.dataDirs[pe.IMAGE_DIRECTORY_ENTRY_IMPORT] = dir
			b.patchImportAddressTables(out, out[idx].virtualAddress, data, layouts)
		}
	}
	if idx := b.findSection(out, ".pdata"); idx >= 0 {
		b.dataDirs[pe.IMAGE_DIRECTORY_ENTRY_EXCEPTION] = pe.DataDirectory{
			VirtualAddress: out[idx].virtualAddress,
			Size:           out[idx].virtualSize,
		}
	}
	return out
}

func (b *embeddedPEBuilder) preservedSectionRVA(sect embeddedPESection) (uint32, bool) {
	switch sect.name {
	case ".text", ".rdata", ".idata", ".data":
	default:
		return 0, false
	}
	if sect.sourceVaddr < b.imageBase || sect.sourceVaddr-b.imageBase > uint64(^uint32(0)) {
		return 0, false
	}
	rva := uint32(sect.sourceVaddr - b.imageBase)
	if rva == 0 || rva%apePEAlign != 0 {
		return 0, false
	}
	return rva, true
}

func (b *embeddedPEBuilder) findSection(sections []embeddedPESection, name string) int {
	for i := range sections {
		if sections[i].name == name {
			return i
		}
	}
	return -1
}

func (b *embeddedPEBuilder) currentHeaderSize() uint32 {
	return uint32(4 + binary.Size(pe.FileHeader{}) + binary.Size(pe.OptionalHeader64{}) + len(b.sections)*40)
}

func (b *embeddedPEBuilder) computeImportLayouts(sections []embeddedPESection) []embeddedImportLayout {
	if len(b.importDLLs) == 0 {
		return nil
	}
	dynamic := b.ctxt.loader.Lookup(".windynamic", 0)
	if dynamic == 0 {
		return nil
	}
	ptrSize := uint64(b.ctxt.Arch.PtrSize)
	base, ok := mapSymbolValueToRVA(sections, uint64(b.ctxt.loader.SymValue(dynamic)))
	if !ok {
		return nil
	}
	layouts := make([]embeddedImportLayout, len(b.importDLLs))
	var off uint64
	for i, dll := range b.importDLLs {
		layouts[i].iatRVA = uint32(base + off)
		off += uint64(len(dll.funcs)+1) * ptrSize
	}
	return layouts
}

func mapSymbolValueToRVA(sections []embeddedPESection, value uint64) (uint64, bool) {
	for _, sect := range sections {
		if sect.sourceVaddr == 0 {
			continue
		}
		end := sect.sourceVaddr + uint64(sect.sourceSize)
		if sect.sourceVaddr <= value && value < end {
			return uint64(sect.virtualAddress) + (value - sect.sourceVaddr), true
		}
	}
	return 0, false
}

func mapSymbolValueToFileOffset(sections []embeddedPESection, value uint64) (uint64, bool) {
	for _, sect := range sections {
		if sect.sourceVaddr == 0 {
			continue
		}
		end := sect.sourceVaddr + uint64(sect.sourceSize)
		if sect.sourceVaddr <= value && value < end {
			return sect.sourceOffset + (value - sect.sourceVaddr), true
		}
	}
	return 0, false
}

func mapRVAToFileOffset(sections []embeddedPESection, rva uint32) (uint64, bool) {
	for _, sect := range sections {
		end := sect.virtualAddress + sect.virtualSize
		if sect.virtualAddress <= rva && rva < end {
			return uint64(sect.pointerToRawData) + uint64(rva-sect.virtualAddress), true
		}
	}
	return 0, false
}

func (b *embeddedPEBuilder) patchImportAddressTables(sections []embeddedPESection, sectionRVA uint32, payload []byte, layouts []embeddedImportLayout) {
	if len(layouts) == 0 || len(payload) == 0 {
		return
	}
	ptrSize := uint64(b.ctxt.Arch.PtrSize)
	for i, dll := range b.importDLLs {
		if i >= len(layouts) {
			break
		}
		iltOff := uint64(layouts[i].iltRVA - sectionRVA)
		iatOff, ok := mapRVAToFileOffset(sections, layouts[i].iatRVA)
		if !ok {
			continue
		}
		size := uint64(len(dll.funcs)+1) * ptrSize
		if iltOff+size > uint64(len(payload)) || iatOff+size > uint64(len(b.elfData)) {
			continue
		}
		copy(b.elfData[iatOff:iatOff+size], payload[iltOff:iltOff+size])
	}
}

func (b *embeddedPEBuilder) normalizeSectionRelocs() error {
	for _, sec := range []embeddedRelocSection{
		{name: ".pdata", syms: sehp.pdata},
		{name: ".xdata", syms: sehp.xdata},
	} {
		if len(sec.syms) == 0 {
			continue
		}
		if b.findSection(b.sections, sec.name) < 0 {
			continue
		}
		for _, s := range sec.syms {
			if err := b.normalizeSymbolRelocs(s); err != nil {
				return fmt.Errorf("%s %s: %w", sec.name, b.ctxt.loader.SymName(s), err)
			}
		}
	}
	return nil
}

func (b *embeddedPEBuilder) normalizeSymbolRelocs(s loader.Sym) error {
	ldr := b.ctxt.loader
	fileBase, ok := mapSymbolValueToFileOffset(b.sections, uint64(ldr.SymValue(s)))
	if !ok {
		return fmt.Errorf("symbol bytes not mapped into embedded PE image")
	}
	rels := ldr.Relocs(s)
	for i := 0; i < rels.Count(); i++ {
		r := rels.At(i)
		switch r.Type() {
		case objabi.R_PEIMAGEOFF:
			if r.Siz() != 4 {
				return fmt.Errorf("unsupported R_PEIMAGEOFF size %d", r.Siz())
			}
			v, err := b.relocRVAValue(r.Sym(), r.Add())
			if err != nil {
				return err
			}
			off := fileBase + uint64(r.Off())
			if off+4 > uint64(len(b.elfData)) {
				return fmt.Errorf("relocation write overflows ELF image")
			}
			binary.LittleEndian.PutUint32(b.elfData[off:], v)
		}
	}
	return nil
}

func (b *embeddedPEBuilder) relocRVAValue(target loader.Sym, add int64) (uint32, error) {
	base, ok := mapSymbolValueToRVA(b.sections, uint64(b.ctxt.loader.SymValue(target)))
	if !ok {
		return 0, fmt.Errorf("relocation target %s is not mapped into embedded PE image", b.ctxt.loader.SymName(target))
	}
	v := int64(base) + add
	if v < 0 || uint64(v) > uint64(^uint32(0)) {
		return 0, fmt.Errorf("relocation target %s overflows RVA space", b.ctxt.loader.SymName(target))
	}
	return uint32(v), nil
}

func (b *embeddedPEBuilder) collectImports() []embeddedImportDLL {
	ldr := b.ctxt.loader
	byDLL := map[string]map[string]embeddedImportFunc{}
	for s := loader.Sym(1); s < loader.Sym(ldr.NSym()); s++ {
		if !ldr.AttrReachable(s) {
			continue
		}
		st := ldr.SymType(s)
		if st != sym.SDYNIMPORT && st != sym.SWINDOWS {
			continue
		}
		dll := ldr.SymDynimplib(s)
		name := ldr.SymExtname(s)
		if dll == "" || name == "" {
			continue
		}
		if i := strings.IndexByte(name, '%'); i >= 0 {
			name = name[:i]
		}
		funcs := byDLL[dll]
		if funcs == nil {
			funcs = map[string]embeddedImportFunc{}
			byDLL[dll] = funcs
		}
		fn := funcs[name]
		if fn.name == "" || uint64(ldr.SymValue(s)) < fn.value {
			funcs[name] = embeddedImportFunc{name: name, value: uint64(ldr.SymValue(s))}
		}
	}
	if len(byDLL) == 0 {
		return nil
	}
	dllNames := make([]string, 0, len(byDLL))
	for dll := range byDLL {
		dllNames = append(dllNames, dll)
	}
	sort.Strings(dllNames)
	out := make([]embeddedImportDLL, 0, len(dllNames))
	for _, dll := range dllNames {
		funcs := make([]embeddedImportFunc, 0, len(byDLL[dll]))
		for _, fn := range byDLL[dll] {
			funcs = append(funcs, fn)
		}
		sort.Slice(funcs, func(i, j int) bool {
			if funcs[i].value != funcs[j].value {
				return funcs[i].value < funcs[j].value
			}
			return funcs[i].name < funcs[j].name
		})
		entry := embeddedImportDLL{name: dll}
		entry.funcs = append(entry.funcs, funcs...)
		out = append(out, entry)
	}
	return out
}

func buildEmbeddedImportPayload(sectionRVA uint32, dlls []embeddedImportDLL, layouts []embeddedImportLayout) ([]byte, pe.DataDirectory, error) {
	const descSize = 20
	const thunkSize = 8
	var buf bytes.Buffer
	descCount := len(dlls) + 1
	buf.Grow(descCount * descSize)
	buf.Write(make([]byte, descCount*descSize))

	if len(layouts) != len(dlls) {
		layouts = make([]embeddedImportLayout, len(dlls))
	}
	hintNameRVAs := make([][]uint32, len(dlls))

	for i, dll := range dlls {
		layouts[i].nameRVA = sectionRVA + uint32(buf.Len())
		writeCString(&buf, dll.name)
	}
	alignBuffer(&buf, 2)
	for i, dll := range dlls {
		hintNameRVAs[i] = make([]uint32, len(dll.funcs))
		for j, fn := range dll.funcs {
			hintNameRVAs[i][j] = sectionRVA + uint32(buf.Len())
			buf.WriteByte(0)
			buf.WriteByte(0)
			writeCString(&buf, fn.name)
			alignBuffer(&buf, 2)
		}
	}
	alignBuffer(&buf, 8)
	for i, dll := range dlls {
		layouts[i].iltRVA = sectionRVA + uint32(buf.Len())
		for _, rva := range hintNameRVAs[i] {
			if err := binary.Write(&buf, binary.LittleEndian, uint64(rva)); err != nil {
				return nil, pe.DataDirectory{}, err
			}
		}
		buf.Write(make([]byte, thunkSize))
		_ = dll
	}
	payload := buf.Bytes()
	for i := range dlls {
		off := i * descSize
		binary.LittleEndian.PutUint32(payload[off:], layouts[i].iltRVA)
		binary.LittleEndian.PutUint32(payload[off+12:], layouts[i].nameRVA)
		binary.LittleEndian.PutUint32(payload[off+16:], layouts[i].iatRVA)
	}
	return payload, pe.DataDirectory{
		VirtualAddress: sectionRVA,
		Size:           uint32(len(payload)),
	}, nil
}

func alignBuffer(buf *bytes.Buffer, align int) {
	if align <= 1 {
		return
	}
	for buf.Len()%align != 0 {
		buf.WriteByte(0)
	}
}

func writeCString(buf *bytes.Buffer, s string) {
	buf.WriteString(s)
	buf.WriteByte(0)
}

func (b *embeddedPEBuilder) build() ([]byte, error) {
	if len(b.sections) == 0 {
		return nil, fmt.Errorf("cannot build embedded PE without sections")
	}
	sizeOfHeaders := apeAlign32(b.currentHeaderSize(), apePEAlign)
	if sizeOfHeaders < apePEHeaderSize {
		sizeOfHeaders = apePEHeaderSize
	}
	last := b.sections[len(b.sections)-1]
	sizeOfImage := apeAlign32(last.virtualAddress+last.virtualSize, apePEAlign)

	out := make([]byte, apePEReserve)
	buf := bytes.NewBuffer(out[:0])
	buf.Write([]byte("PE\x00\x00"))
	fh := pe.FileHeader{
		Machine:              b.cfg.Machine,
		NumberOfSections:     uint16(len(b.sections)),
		TimeDateStamp:        0,
		PointerToSymbolTable: 0,
		NumberOfSymbols:      0,
		SizeOfOptionalHeader: uint16(binary.Size(pe.OptionalHeader64{})),
		// The image is mapped at a fixed base and carries no base
		// relocations, so DYNAMIC_BASE is off. Declare that honestly:
		// a PE without .reloc and without RELOCS_STRIPPED is an internally
		// inconsistent header (and a well-known packer heuristic).
		Characteristics: pe.IMAGE_FILE_EXECUTABLE_IMAGE | pe.IMAGE_FILE_LARGE_ADDRESS_AWARE | pe.IMAGE_FILE_RELOCS_STRIPPED,
	}
	if err := binary.Write(buf, binary.LittleEndian, &fh); err != nil {
		return nil, err
	}
	oh := pe.OptionalHeader64{
		Magic:                       0x20b,
		MajorLinkerVersion:          14,
		MinorLinkerVersion:          15,
		SizeOfCode:                  b.sumCodeSize(),
		SizeOfInitializedData:       b.sumInitializedDataSize(),
		AddressOfEntryPoint:         b.entryRVA,
		BaseOfCode:                  b.sections[0].virtualAddress,
		ImageBase:                   b.imageBase,
		SectionAlignment:            apePEAlign,
		FileAlignment:               apePEAlign,
		MajorOperatingSystemVersion: 10,
		MinorOperatingSystemVersion: 0,
		MajorImageVersion:           0,
		MinorImageVersion:           0,
		MajorSubsystemVersion:       PeMinimumTargetMajorVersion,
		MinorSubsystemVersion:       PeMinimumTargetMinorVersion,
		Win32VersionValue:           0,
		SizeOfImage:                 sizeOfImage,
		SizeOfHeaders:               sizeOfHeaders,
		CheckSum:                    0,
		Subsystem:                   pe.IMAGE_SUBSYSTEM_WINDOWS_CUI,
		DllCharacteristics:          pe.IMAGE_DLLCHARACTERISTICS_TERMINAL_SERVER_AWARE | pe.IMAGE_DLLCHARACTERISTICS_NX_COMPAT,
		SizeOfStackReserve:          0x200000, // match the stock Go windows/amd64 PE
		SizeOfStackCommit:           0x1000,
		SizeOfHeapReserve:           0x100000,
		SizeOfHeapCommit:            0x1000,
		LoaderFlags:                 0,
		NumberOfRvaAndSizes:         uint32(len(b.dataDirs)),
	}
	oh.DataDirectory = b.dataDirs
	if err := binary.Write(buf, binary.LittleEndian, &oh); err != nil {
		return nil, err
	}
	// PE section names are expected to be unique; repeating ".rdata" three
	// times looks like a hand-assembled/packed image to scanners (and to some
	// debuggers). Disambiguate the duplicates with the classic "/n" form.
	sectionName := func(i int) string {
		name := b.sections[i].name
		for j := 0; j < i; j++ {
			if b.sections[j].name == name {
				return fmt.Sprintf("/%d", 4+i)
			}
		}
		return name
	}
	for i, sect := range b.sections {
		var hdr [40]byte
		copy(hdr[:8], []byte(sectionName(i)))
		binary.LittleEndian.PutUint32(hdr[8:], sect.virtualSize)
		binary.LittleEndian.PutUint32(hdr[12:], sect.virtualAddress)
		binary.LittleEndian.PutUint32(hdr[16:], sect.sizeOfRawData)
		binary.LittleEndian.PutUint32(hdr[20:], sect.pointerToRawData)
		binary.LittleEndian.PutUint32(hdr[36:], sect.characteristics)
		buf.Write(hdr[:])
	}
	if len(b.importData) != 0 {
		importOff := int(b.sections[b.findSection(b.sections, ".idata")].sourceOffset - b.fileOffset)
		if importOff+len(b.importData) > len(out) {
			return nil, fmt.Errorf("embedded PE import payload exceeds reserved placeholder %d", apePEReserve)
		}
		copy(out[importOff:], b.importData)
	}
	b.debugDump()
	if buf.Len() > apePEReserve {
		return nil, fmt.Errorf("embedded PE header %d exceeds reserved placeholder %d", buf.Len(), apePEReserve)
	}
	return out, nil
}

func (b *embeddedPEBuilder) debugDump() {
	if os.Getenv("GOSMO_DEBUG_APE_PE") == "" {
		return
	}
	fmt.Fprintf(os.Stderr, "ape_pe entry=%#x imageBase=%#x fileOff=%#x\n", b.entryRVA, b.imageBase, b.fileOffset)
	if s := b.ctxt.loader.Lookup(apePEEntryName, 0); s != 0 {
		fmt.Fprintf(os.Stderr, "ape_pe entry symbol %s ABI0 value=%#x\n", apePEEntryName, uint64(b.ctxt.loader.SymValue(s))-b.imageBase)
	}
	if s := b.ctxt.loader.Lookup(apePEEntryName, abiInternalVer); s != 0 {
		fmt.Fprintf(os.Stderr, "ape_pe entry symbol %s ABIInternal value=%#x\n", apePEEntryName, uint64(b.ctxt.loader.SymValue(s))-b.imageBase)
	}
	if s := b.ctxt.loader.Lookup("_rt0_amd64_cosmo_windows", 0); s != 0 {
		fmt.Fprintf(os.Stderr, "ape_pe entry symbol ABI0 value=%#x\n", uint64(b.ctxt.loader.SymValue(s))-b.imageBase)
	}
	if s := b.ctxt.loader.Lookup("_rt0_amd64_cosmo_windows", abiInternalVer); s != 0 {
		fmt.Fprintf(os.Stderr, "ape_pe entry symbol ABIInternal value=%#x\n", uint64(b.ctxt.loader.SymValue(s))-b.imageBase)
	}
	fmt.Fprintf(os.Stderr, "ape_pe linker entryvalue=%#x\n", uint64(Entryvalue(b.ctxt))-b.imageBase)
	fmt.Fprintf(os.Stderr, "ape_pe selected entryvalue=%#x\n", b.computeEntryValue()-b.imageBase)
	imports := b.collectImports()
	layouts := b.computeImportLayouts(b.sections)
	fmt.Fprintf(os.Stderr, "ape_pe imports=%d import_dir=%#x/%#x exception_dir=%#x/%#x\n",
		len(imports),
		b.dataDirs[pe.IMAGE_DIRECTORY_ENTRY_IMPORT].VirtualAddress,
		b.dataDirs[pe.IMAGE_DIRECTORY_ENTRY_IMPORT].Size,
		b.dataDirs[pe.IMAGE_DIRECTORY_ENTRY_EXCEPTION].VirtualAddress,
		b.dataDirs[pe.IMAGE_DIRECTORY_ENTRY_EXCEPTION].Size,
	)
	for i, dll := range imports {
		var layout embeddedImportLayout
		if i < len(layouts) {
			layout = layouts[i]
		}
		fmt.Fprintf(os.Stderr, "ape_pe import dll=%s funcs=%d ilt=%#x iat=%#x name=%#x\n",
			dll.name, len(dll.funcs), layout.iltRVA, layout.iatRVA, layout.nameRVA)
	}
	for _, sect := range b.sections {
		fmt.Fprintf(os.Stderr, "ape_pe section %s va=%#x raw=%#x vsize=%#x rawsz=%#x src=%#x/%#x\n",
			sect.name, sect.virtualAddress, sect.pointerToRawData, sect.virtualSize, sect.sizeOfRawData, sect.sourceOffset, sect.sourceSize)
	}
	if dynamic := b.ctxt.loader.Lookup(".windynamic", 0); dynamic != 0 {
		mapped, ok := mapSymbolValueToRVA(b.sections, uint64(b.ctxt.loader.SymValue(dynamic)))
		fmt.Fprintf(os.Stderr, "ape_pe .windynamic value=%#x size=%#x\n",
			uint64(b.ctxt.loader.SymValue(dynamic))-b.imageBase,
			uint64(b.ctxt.loader.SymSize(dynamic)))
		fmt.Fprintf(os.Stderr, "ape_pe .windynamic mapped=%#x ok=%v\n", mapped, ok)
	}
}

func (b *embeddedPEBuilder) sumCodeSize() uint32 {
	var n uint32
	for _, sect := range b.sections {
		if sect.characteristics&pe.IMAGE_SCN_CNT_CODE != 0 {
			n += sect.sizeOfRawData
		}
	}
	return n
}

func (b *embeddedPEBuilder) sumInitializedDataSize() uint32 {
	var n uint32
	for _, sect := range b.sections {
		if sect.characteristics&pe.IMAGE_SCN_CNT_CODE == 0 && sect.characteristics&pe.IMAGE_SCN_CNT_INITIALIZED_DATA != 0 {
			n += sect.sizeOfRawData
		}
	}
	return n
}

func pePlaceholderSection(elfData []byte, shndx uint16) (elfSectionInfo, error) {
	count := elfSectionHeaderCount(elfData)
	if shndx >= uint16(count) {
		return elfSectionInfo{}, fmt.Errorf("%s section index out of range", apePESymbolName)
	}
	return elfSectionHeader(elfData, int(shndx))
}

type elfSymbolInfo struct {
	value   uint64
	section uint16
}

type elfSectionInfo struct {
	addr   uint64
	offset uint64
	size   uint64
}

func locateELFSymbol(elfData []byte, name string) (elfSymbolInfo, bool, error) {
	shnum := elfSectionHeaderCount(elfData)
	for i := 0; i < shnum; i++ {
		sh, err := elfSectionHeader(elfData, i)
		if err != nil {
			return elfSymbolInfo{}, false, err
		}
		shoff := elfSectionOffset(elfData, i)
		if binary.LittleEndian.Uint32(elfData[shoff+4:shoff+8]) != elfSectionSymtab {
			continue
		}
		link := binary.LittleEndian.Uint32(elfData[shoff+40 : shoff+44])
		entsize := binary.LittleEndian.Uint64(elfData[shoff+56 : shoff+64])
		if entsize == 0 {
			continue
		}
		strtab, err := elfSectionHeader(elfData, int(link))
		if err != nil {
			return elfSymbolInfo{}, false, err
		}
		for off := sh.offset; off+entsize <= sh.offset+sh.size; off += entsize {
			stName := binary.LittleEndian.Uint32(elfData[off : off+4])
			if stName >= uint32(strtab.size) {
				continue
			}
			symName := readELFString(elfData[strtab.offset:strtab.offset+strtab.size], int(stName))
			if symName != name {
				continue
			}
			return elfSymbolInfo{
				value:   binary.LittleEndian.Uint64(elfData[off+8 : off+16]),
				section: binary.LittleEndian.Uint16(elfData[off+6 : off+8]),
			}, true, nil
		}
	}
	return elfSymbolInfo{}, false, nil
}

func elfSectionHeaderCount(elfData []byte) int {
	return int(binary.LittleEndian.Uint16(elfData[60:62]))
}

func elfSectionOffset(elfData []byte, i int) uint64 {
	shoff := binary.LittleEndian.Uint64(elfData[40:48])
	shentsize := uint64(binary.LittleEndian.Uint16(elfData[58:60]))
	return shoff + uint64(i)*shentsize
}

func elfSectionHeader(elfData []byte, i int) (elfSectionInfo, error) {
	off := elfSectionOffset(elfData, i)
	if off+64 > uint64(len(elfData)) {
		return elfSectionInfo{}, fmt.Errorf("ELF section header %d overflows image", i)
	}
	return elfSectionInfo{
		addr:   binary.LittleEndian.Uint64(elfData[off+16 : off+24]),
		offset: binary.LittleEndian.Uint64(elfData[off+24 : off+32]),
		size:   binary.LittleEndian.Uint64(elfData[off+32 : off+40]),
	}, nil
}

func readELFString(strtab []byte, off int) string {
	if off < 0 || off >= len(strtab) {
		return ""
	}
	end := off
	for end < len(strtab) && strtab[end] != 0 {
		end++
	}
	return string(strtab[off:end])
}

func apeAlign32(x, a uint32) uint32 {
	return (x + a - 1) &^ (a - 1)
}
