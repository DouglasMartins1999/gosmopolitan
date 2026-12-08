// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package cosmoape builds Actually Portable Executable files for GOOS=cosmo.
//
// The package is intentionally separate from cmd/link/internal/ld so the APE
// writer can grow into an apelink-compatible multi-input builder and be reused
// by a standalone go tool.
package cosmoape

import (
	"bytes"
	"cmd/internal/sys"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	// HeaderSize is the fixed prologue reservation used by the current linker
	// integration. Future pass-based layout should make this dynamic.
	HeaderSize = 131072

	apeCacheVersion = "gosmo1"

	pageSize4K  = 4096
	pageSize16K = 16384

	// dosPEHeaderOffset is kept as the historical DOS/APE prologue PE slot
	// baseline. Real Windows support patches e_lfanew to the linked ape_pe
	// image instead of writing a synthetic header here.
	dosPEHeaderOffset      = 0x80
	dosELfanewOffset       = 0x3c
	apeWindowsScriptOffset = 0x400
	apeUnixScriptOffset    = 0x80
	apeBlobAlignment       = 8

	elfMagic        = "\x7fELF"
	elfClass64      = 2
	elfDataLSB      = 1
	elfOSABIFreeBSD = 9
	elfMachineAMD64 = 0x3E
	elfMachineARM64 = 0xB7

	elfSectionSymtab = 2
	elfSectionStrtab = 3

	peMachineAMD64            = 0x8664
	peMachineARM64            = 0xAA64
	peOptionalHeader64        = 0x20b
	peFileExecutableImage     = 0x0002
	peFileLargeAddressAware   = 0x0020
	peFileDLL                 = 0x2000
	peSubsystemWindowsGUI     = 2
	peSubsystemWindowsCUI     = 3
	peSectionCNTCode          = 0x00000020
	peSectionCNTInitialized   = 0x00000040
	peSectionCNTUninitialized = 0x00000080
	peImportDirectoryIndex    = 1

	zipLocalFileMagic   = 0x04034b50
	zipCentralFileMagic = 0x02014b50
	zipEOCDMagic        = 0x06054b50
	zipDataDescMagic    = 0x08074b50
	zipLocalMinSize     = 30
	zipCentralMinSize   = 46
	zipEOCDMinSize      = 22
	zipMaxEntries       = 65534
	zipMaxComment       = 65535
	zipMaxImageSize     = 1<<31 - 1
	zipFlagDataDesc     = 1 << 3
)

// SupportVector describes the host families an APE image should target.
type SupportVector uint32

const (
	SupportUnix SupportVector = 1 << iota
	SupportXNU
	SupportWindows
)

const DefaultSupport = SupportUnix | SupportXNU | SupportWindows

// Strategy is the outer executable container selected by the builder. It
// mirrors Cosmopolitan apelink's high-level strategies, while keeping APE as
// the default portable GOOS=cosmo output.
type Strategy int

const (
	StrategyAuto Strategy = iota
	StrategyAPE
	StrategyELF
	StrategyPE
	StrategyMacho
	StrategyApelink
)

func (s Strategy) String() string {
	switch s {
	case StrategyAuto:
		return "auto"
	case StrategyAPE:
		return "ape"
	case StrategyELF:
		return "elf"
	case StrategyPE:
		return "pe"
	case StrategyMacho:
		return "macho"
	case StrategyApelink:
		return "apelink"
	default:
		return fmt.Sprintf("Strategy(%d)", int(s))
	}
}

// DarwinLoaders are gzip-compressed APE loaders embedded in the shell prologue.
type DarwinLoaders struct {
	ARM64 []byte
	AMD64 []byte
}

// UnixLoaders are gzip-compressed host-generic APE interpreters embedded in the
// shell prologue for Unix-like hosts that execute APE via /bin/sh.
type UnixLoaders struct {
	ARM64 []byte
	AMD64 []byte
}

// DefaultDarwinLoaders returns the gzip-compressed Darwin loader blobs installed
// with this GOROOT, falling back to the committed loader blobs when needed.
func DefaultDarwinLoaders() DarwinLoaders {
	return DarwinLoaders{
		ARM64: ReadDefaultLoader("darwin_arm64", "ape-darwin-arm64.gz"),
		AMD64: ReadDefaultLoader("darwin_amd64", "ape-darwin-amd64.gz"),
	}
}

// DefaultUnixLoaders returns the gzip-compressed host-generic Unix loader blobs.
func DefaultUnixLoaders() UnixLoaders {
	return UnixLoaders{
		ARM64: ReadDefaultUnixLoader("linux_arm64", "ape-unix-arm64.gz"),
		AMD64: ReadDefaultUnixLoader("linux_amd64", "ape-unix-amd64.gz"),
	}
}

// ReadDefaultUnixLoader reads an installed or committed host-generic Unix loader blob.
func ReadDefaultUnixLoader(toolDir, name string) []byte {
	goroot := runtime.GOROOT()
	if goroot == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(goroot, "pkg", "tool", toolDir, name),
		filepath.Join(goroot, "src", "gosmopolitan", "pkg", "tool", toolDir, name),
		filepath.Join(goroot, "ape", name),
		filepath.Join(goroot, "ape", "gosmopolitan", "pkg", "tool", toolDir, name),
	}
	for _, candidate := range candidates {
		if data, err := os.ReadFile(candidate); err == nil {
			return data
		}
	}
	return nil
}

// ReadDefaultLoader reads an installed APE loader blob by tool directory/name.
func ReadDefaultLoader(toolDir, name string) []byte {
	for _, candidate := range DefaultLoaderPaths(toolDir, name) {
		if data, err := os.ReadFile(candidate); err == nil {
			return data
		}
	}
	return nil
}

// DefaultLoaderPaths returns deterministic loader lookup paths for this GOROOT.
func DefaultLoaderPaths(toolDir, name string) []string {
	goroot := runtime.GOROOT()
	if goroot == "" {
		return nil
	}
	return []string{
		filepath.Join(goroot, "pkg", "tool", toolDir, name),
		filepath.Join(goroot, "src", "gosmopolitan", "pkg", "tool", toolDir, name),
		filepath.Join(goroot, "ape", name),
		filepath.Join(goroot, "ape", "gosmopolitan", "pkg", "tool", toolDir, name),
	}
}

// SingleInput describes the current go-linker integration point: one ELF
// payload plus the Darwin loaders that make it executable on macOS.
type SingleInput struct {
	ELF     []byte
	Arch    sys.ArchFamily
	Loaders DarwinLoaders
	Unix    UnixLoaders
}

// BuildSingle wraps one linker-produced ELF as an APE file.
func BuildSingle(in SingleInput) ([]byte, error) {
	return Build(BuildConfig{
		Inputs: []Input{{
			ELF:  in.ELF,
			Arch: in.Arch,
		}},
		Loaders: in.Loaders,
		Unix:    in.Unix,
	})
}

// Input is one architecture-specific ELF payload to include in an APE file.
type Input struct {
	ELF      []byte
	Arch     sys.ArchFamily
	PEHeader []byte
	PELfanew uint32
}

// BuildConfig configures APE generation.
type BuildConfig struct {
	Inputs      []Input
	Loaders     DarwinLoaders
	Unix        UnixLoaders
	Assets      []ZipAsset
	Support     SupportVector
	Strategy    Strategy
	DebugMagic  bool
	CustomShell string
}

// Build wraps one or more linker-produced ELFs as an APE file.
func Build(cfg BuildConfig) ([]byte, error) {
	if len(cfg.Inputs) == 0 {
		return nil, fmt.Errorf("missing ELF input")
	}
	if cfg.Support == 0 {
		cfg.Support = DefaultSupport
	}
	strategy, err := chooseStrategy(cfg)
	if err != nil {
		return nil, err
	}
	if strategy == StrategyELF {
		return buildELF(cfg.Inputs)
	}
	layout, err := planLayout(cfg.Inputs, HeaderSize, cfg.Assets)
	if err != nil {
		return nil, err
	}
	payloads := layout.Payloads

	strictWindows := strategy == StrategyPE
	peImages, effectiveSupport, err := preparePortableExecutables(payloads, cfg.Support, strictWindows)
	if err != nil {
		return nil, err
	}

	switch strategy {
	case StrategyAPE, StrategyPE:
	case StrategyMacho:
		return nil, fmt.Errorf("%s strategy is not implemented yet", strategy)
	default:
		return nil, fmt.Errorf("unknown APE strategy %d", int(strategy))
	}

	header, err := makeAPEHeader(payloads, cfg.Loaders, cfg.Unix, effectiveSupport, cfg.DebugMagic, cfg.CustomShell, peImages)
	if err != nil {
		return nil, err
	}

	out := make([]byte, int(layout.Size))
	copy(out, header)
	for _, p := range payloads {
		image := append([]byte(nil), p.Image...)
		patchPayloadOffsetRelocs(image, p.OffsetRelocs, p.Offset-p.MinLoad)
		copy(out[p.Offset:], image)
	}
	writeZipAssets(out, layout.Assets, payloadsEnd(payloads))
	return out, nil
}

func chooseStrategy(cfg BuildConfig) (Strategy, error) {
	if cfg.Strategy != StrategyAuto {
		switch cfg.Strategy {
		case StrategyAPE, StrategyELF, StrategyPE, StrategyMacho:
			return cfg.Strategy, nil
		case StrategyApelink:
			return chooseApelinkStrategy(cfg), nil
		default:
			return StrategyAuto, fmt.Errorf("unknown APE strategy %d", int(cfg.Strategy))
		}
	}
	// Preserve GOOS=cosmo's portable semantics. Even when a support vector only
	// names one family, auto still means "portable APE container" rather than an
	// assimilated native executable.
	return StrategyAPE, nil
}

func chooseApelinkStrategy(cfg BuildConfig) Strategy {
	if len(cfg.Inputs) == 1 && cfg.Support&(SupportWindows|SupportXNU) == 0 {
		return StrategyELF
	}
	if len(cfg.Inputs) == 1 && cfg.Support == SupportXNU {
		return StrategyMacho
	}
	if len(cfg.Inputs) == 1 && cfg.Support&^(SupportWindows|SupportXNU) == 0 {
		return StrategyPE
	}
	return StrategyAPE
}

func buildELF(inputs []Input) ([]byte, error) {
	if len(inputs) != 1 {
		return nil, fmt.Errorf("elf strategy requires exactly one input")
	}
	input := inputs[0]
	elfData := append([]byte(nil), input.ELF...)
	if err := validateELFInput(elfData, input.Arch); err != nil {
		return nil, err
	}
	return elfData, nil
}

type layoutPlan struct {
	HeaderSize uint64
	Payloads   []payload
	Assets     []ZipAsset
	Size       uint64
}

func planLayout(inputs []Input, headerSize uint64, assets []ZipAsset) (layoutPlan, error) {
	if headerSize == 0 {
		return layoutPlan{}, fmt.Errorf("missing APE header size")
	}
	layout := layoutPlan{
		HeaderSize: headerSize,
		Payloads:   make([]payload, 0, len(inputs)),
		Size:       headerSize,
	}
	for _, asset := range assets {
		if err := appendZipAsset(&layout.Assets, asset); err != nil {
			return layoutPlan{}, err
		}
	}
	for _, input := range inputs {
		elfData := append([]byte(nil), input.ELF...)
		if err := validateELFInput(elfData, input.Arch); err != nil {
			return layoutPlan{}, err
		}
		if err := collectZipAssetsFromELF(&layout.Assets, elfData); err != nil {
			return layoutPlan{}, err
		}
		p, err := analyzePayload(elfData, input.Arch)
		if err != nil {
			return layoutPlan{}, err
		}
		layout.Size = alignThirdPassOffset(layout.Size, p)
		p.Offset = layout.Size
		p.Size = uint64(len(p.Image))
		layout.Payloads = append(layout.Payloads, payload{
			ELF:          p.ELF,
			Image:        p.Image,
			Arch:         p.Arch,
			PEHeader:     append([]byte(nil), input.PEHeader...),
			PELfanew:     input.PELfanew,
			Offset:       p.Offset,
			Size:         p.Size,
			MinLoad:      p.MinLoad,
			MaxLoad:      p.MaxLoad,
			OffsetRelocs: p.OffsetRelocs,
			NeedsPEAlign: p.NeedsPEAlign,
			NeedsMacho:   p.NeedsMacho,
		})
		layout.Size += p.Size
	}
	if err := validatePayloads(layout.Payloads); err != nil {
		return layoutPlan{}, err
	}
	assetsSize := zipAssetsSize(layout.Assets)
	if assetsSize != 0 && layout.Size+assetsSize > zipMaxImageSize {
		return layoutPlan{}, fmt.Errorf("more than 2gb of zip files not supported yet")
	}
	layout.Size += assetsSize
	return layout, nil
}

func validateELFInput(elfData []byte, arch sys.ArchFamily) error {
	if len(elfData) < 64 || string(elfData[0:4]) != elfMagic {
		return fmt.Errorf("input file is not a valid ELF binary")
	}
	if got := binary.LittleEndian.Uint16(elfData[18:20]); got != archMachine(arch) {
		return fmt.Errorf("%s input has ELF machine 0x%x", archName(arch), got)
	}
	return nil
}

func analyzePayload(elfData []byte, arch sys.ArchFamily) (payload, error) {
	p := payload{
		ELF:        elfData,
		Arch:       arch,
		NeedsMacho: arch == sys.AMD64,
	}
	loads, err := elfLoadSegments(elfData)
	if err != nil {
		return payload{}, err
	}
	if len(loads) == 0 {
		return payload{}, fmt.Errorf("%s input has no PT_LOAD segments", archName(arch))
	}
	p.MinLoad = loads[0].offset
	p.MaxLoad = loads[0].offset + loads[0].filesz
	for _, load := range loads {
		if load.offset < p.MinLoad {
			p.MinLoad = load.offset
		}
		if load.offset+load.filesz > p.MaxLoad {
			p.MaxLoad = load.offset + load.filesz
		}
	}
	if p.MaxLoad < p.MinLoad || p.MaxLoad > uint64(len(elfData)) {
		return payload{}, fmt.Errorf("%s PT_LOAD file range overflows input", archName(arch))
	}
	if err := validateProgramHeaderImageRange(elfData, p.MinLoad, p.MaxLoad); err != nil {
		// Linux execve validates the on-disk ELF layout, not just PT_LOAD ranges.
		// If the linker leaves PHDR/INTERP outside PT_LOAD coverage, preserve the
		// full file image in the extracted payload so the kernel sees a coherent ELF.
		p.MinLoad = 0
		p.MaxLoad = uint64(len(elfData))
		if err := validateProgramHeaderImageRange(elfData, p.MinLoad, p.MaxLoad); err != nil {
			return payload{}, err
		}
	}
	p.Image = append([]byte(nil), elfData[p.MinLoad:p.MaxLoad]...)
	offsetRelocs, err := elfOffsetRelocs(elfData, p.MinLoad, p.MaxLoad)
	if err != nil {
		return payload{}, err
	}
	p.OffsetRelocs = offsetRelocs
	if arch == sys.AMD64 {
		if pe, ok, err := findPortableExecutable(&p); err != nil {
			return payload{}, err
		} else if ok {
			p.NeedsPEAlign = true
			if pe.maxRawEnd > p.MaxLoad {
				if pe.maxRawEnd > uint64(len(elfData)) {
					return payload{}, fmt.Errorf("portable executable raw data overflows %s input", archName(arch))
				}
				p.MaxLoad = pe.maxRawEnd
				p.Image = append(p.Image[:0], elfData[p.MinLoad:p.MaxLoad]...)
				offsetRelocs, err = elfOffsetRelocs(elfData, p.MinLoad, p.MaxLoad)
				if err != nil {
					return payload{}, err
				}
				p.OffsetRelocs = offsetRelocs
			}
		}
	}
	return p, nil
}

func validateProgramHeaderImageRange(elfData []byte, minLoad, maxLoad uint64) error {
	elfPhoff := binary.LittleEndian.Uint64(elfData[32:40])
	elfPhnum := binary.LittleEndian.Uint16(elfData[56:58])
	phentsize := uint64(binary.LittleEndian.Uint16(elfData[54:56]))
	phsize := uint64(elfPhnum) * phentsize
	if phentsize != 0 && phsize/phentsize != uint64(elfPhnum) {
		return fmt.Errorf("ELF program header table size overflows")
	}
	if elfPhoff > elfPhoff+phsize {
		return fmt.Errorf("ELF program header table overflows input")
	}
	if elfPhoff < minLoad || elfPhoff+phsize > maxLoad {
		return fmt.Errorf("ELF program header table is outside PT_LOAD file image")
	}
	elfShoff := binary.LittleEndian.Uint64(elfData[40:48])
	elfShentsize := uint64(binary.LittleEndian.Uint16(elfData[58:60]))
	elfShnum := binary.LittleEndian.Uint16(elfData[60:62])
	if elfShoff != 0 && elfShentsize != 0 && elfShnum != 0 {
		shsize := uint64(elfShnum) * elfShentsize
		if shsize/elfShentsize != uint64(elfShnum) {
			return fmt.Errorf("ELF section header table size overflows")
		}
		if elfShoff > elfShoff+shsize {
			return fmt.Errorf("ELF section header table overflows input")
		}
		if elfShoff < minLoad || elfShoff+shsize > maxLoad {
			return fmt.Errorf("ELF section header table is outside PT_LOAD file image")
		}
	}
	for i := 0; i < int(elfPhnum); i++ {
		phoff := int(elfPhoff) + i*int(phentsize)
		if phoff+56 > len(elfData) {
			return fmt.Errorf("ELF program header table overflows input")
		}
		pOffset := binary.LittleEndian.Uint64(elfData[phoff+8 : phoff+16])
		pFilesz := binary.LittleEndian.Uint64(elfData[phoff+32 : phoff+40])
		if pFilesz == 0 {
			continue
		}
		if pOffset > pOffset+pFilesz {
			return fmt.Errorf("ELF program header file range overflows")
		}
		if pOffset < minLoad || pOffset+pFilesz > maxLoad {
			return fmt.Errorf("ELF program header file range is outside PT_LOAD file image")
		}
	}
	return nil
}

type elfLoadSegment struct {
	offset uint64
	filesz uint64
}

func elfLoadSegments(elfData []byte) ([]elfLoadSegment, error) {
	elfPhoff := binary.LittleEndian.Uint64(elfData[32:40])
	elfPhnum := binary.LittleEndian.Uint16(elfData[56:58])
	phentsize := int(binary.LittleEndian.Uint16(elfData[54:56]))
	var loads []elfLoadSegment
	for i := 0; i < int(elfPhnum); i++ {
		phoff := int(elfPhoff) + i*phentsize
		if phoff+56 > len(elfData) {
			return nil, fmt.Errorf("ELF program header table overflows input")
		}
		if binary.LittleEndian.Uint32(elfData[phoff:phoff+4]) != 1 { // PT_LOAD
			continue
		}
		pOffset := binary.LittleEndian.Uint64(elfData[phoff+8 : phoff+16])
		pFilesz := binary.LittleEndian.Uint64(elfData[phoff+32 : phoff+40])
		loads = append(loads, elfLoadSegment{offset: pOffset, filesz: pFilesz})
	}
	return loads, nil
}

func elfOffsetRelocs(elfData []byte, minLoad, maxLoad uint64) ([]offsetReloc, error) {
	elfPhoff := binary.LittleEndian.Uint64(elfData[32:40])
	elfPhnum := binary.LittleEndian.Uint16(elfData[56:58])
	phentsize := int(binary.LittleEndian.Uint16(elfData[54:56]))
	var relocs []offsetReloc
	for i := 0; i < int(elfPhnum); i++ {
		phoff := int(elfPhoff) + i*phentsize
		if phoff+56 > len(elfData) {
			return nil, fmt.Errorf("ELF program header table overflows input")
		}
		pType := binary.LittleEndian.Uint32(elfData[phoff : phoff+4])
		if pType != 1 && pType != 2 { // PT_LOAD or PT_DYNAMIC
			continue
		}
		field := uint64(phoff + 8)
		if field < minLoad || field+8 > maxLoad {
			continue
		}
		relocs = append(relocs, offsetReloc{Off: field - minLoad})
	}
	return relocs, nil
}

type payload struct {
	ELF          []byte
	Image        []byte
	Arch         sys.ArchFamily
	PEHeader     []byte
	PELfanew     uint32
	Offset       uint64
	Size         uint64
	MinLoad      uint64
	MaxLoad      uint64
	OffsetRelocs []offsetReloc
	NeedsPEAlign bool
	NeedsMacho   bool
}

type offsetReloc struct {
	Off uint64
}

// ZipAsset is a local-file plus central-directory record preserved in the
// final APE ZIP trailer.
type ZipAsset struct {
	Name           string
	Local          []byte
	Central        []byte
	CRC32          uint32
	CompressedSize uint32
}

type peImageSet struct {
	eLfanew uint32
	header  []byte
}

type loaderBlob struct {
	placeholder string
	data        []byte
	offset      int
}

type reservedRange struct {
	start int
	end   int
}

type shellBuilder struct {
	bytes.Buffer
}

func (b *shellBuilder) line(s string) {
	b.WriteString(s)
	b.WriteByte('\n')
}

func (b *shellBuilder) linef(format string, args ...any) {
	fmt.Fprintf(&b.Buffer, format, args...)
	b.WriteByte('\n')
}

func patchPayloadOffsetRelocs(image []byte, relocs []offsetReloc, skew uint64) {
	for _, reloc := range relocs {
		if reloc.Off+8 > uint64(len(image)) {
			continue
		}
		old := binary.LittleEndian.Uint64(image[reloc.Off : reloc.Off+8])
		binary.LittleEndian.PutUint64(image[reloc.Off:reloc.Off+8], old+skew)
	}
}

func payloadsEnd(payloads []payload) uint64 {
	var end uint64
	for _, p := range payloads {
		if p.Offset+p.Size > end {
			end = p.Offset + p.Size
		}
	}
	return end
}

func zipAssetsSize(assets []ZipAsset) uint64 {
	if len(assets) == 0 {
		return 0
	}
	var n uint64
	for _, asset := range assets {
		n += uint64(len(asset.Local))
		n += uint64(len(asset.Central))
	}
	return n + zipEOCDMinSize
}

func writeZipAssets(out []byte, assets []ZipAsset, offset uint64) {
	if len(assets) == 0 {
		return
	}
	lp := offset
	cp := offset
	for _, asset := range assets {
		cp += uint64(len(asset.Local))
	}
	cdirOffset := cp
	for _, asset := range assets {
		local := asset.Local
		central := append([]byte(nil), asset.Central...)
		binary.LittleEndian.PutUint32(central[42:46], uint32(lp))
		copy(out[lp:], local)
		lp += uint64(len(local))
		copy(out[cp:], central)
		cp += uint64(len(central))
	}
	eocd := make([]byte, zipEOCDMinSize)
	binary.LittleEndian.PutUint32(eocd[0:4], zipEOCDMagic)
	binary.LittleEndian.PutUint16(eocd[8:10], uint16(len(assets)))
	binary.LittleEndian.PutUint16(eocd[10:12], uint16(len(assets)))
	binary.LittleEndian.PutUint32(eocd[12:16], uint32(cp-cdirOffset))
	binary.LittleEndian.PutUint32(eocd[16:20], uint32(cdirOffset))
	copy(out[cp:], eocd)
}

func align(x uint64, a uint64) uint64 {
	return (x + a - 1) &^ (a - 1)
}

func alignThirdPassOffset(offset uint64, p payload) uint64 {
	imageAlign := pageSizeForArch(p.Arch)
	if p.NeedsPEAlign {
		imageAlign = max(imageAlign, 65536)
	}
	if p.NeedsMacho {
		imageAlign = max(imageAlign, pageSizeForArch(p.Arch))
	}
	for offset&(imageAlign-1) != p.MinLoad&(imageAlign-1) {
		offset++
	}
	return offset
}

func max(a, b uint64) uint64 {
	if a > b {
		return a
	}
	return b
}

func alignELFOffset(offset uint64, arch sys.ArchFamily) uint64 {
	pageSize := uint64(pageSize4K)
	if arch == sys.ARM64 {
		pageSize = pageSize16K
	}
	return align(offset, pageSize)
}

func archName(arch sys.ArchFamily) string {
	switch arch {
	case sys.ARM64:
		return "arm64"
	default:
		return "amd64"
	}
}

func archMachine(arch sys.ArchFamily) uint16 {
	switch arch {
	case sys.ARM64:
		return elfMachineARM64
	default:
		return elfMachineAMD64
	}
}

func payloadForArch(payloads []payload, arch sys.ArchFamily) (payload, bool) {
	for _, p := range payloads {
		if p.Arch == arch {
			return p, true
		}
	}
	return payload{}, false
}

func machineIf(arch sys.ArchFamily, indent string) string {
	switch arch {
	case sys.ARM64:
		return indent + `if [ "$m" = aarch64 ] || [ "$m" = arm64 ] || [ "$m" = arm64e ] || [ "$m" = evbarm ] || [ "$m" = earmv8hf ]; then
`
	default:
		return indent + `if [ "$m" = x86_64 ] || [ "$m" = amd64 ] || [ "$m" = x64 ]; then
`
	}
}

func validatePayloads(payloads []payload) error {
	seen := map[sys.ArchFamily]bool{}
	for _, p := range payloads {
		if seen[p.Arch] {
			return fmt.Errorf("multiple ELFs for %s", archName(p.Arch))
		}
		seen[p.Arch] = true
		if got := binary.LittleEndian.Uint16(p.ELF[18:20]); got != archMachine(p.Arch) {
			return fmt.Errorf("%s input has ELF machine 0x%x", archName(p.Arch), got)
		}
	}
	return nil
}

func preparePortableExecutables(payloads []payload, support SupportVector, strict bool) (peImageSet, SupportVector, error) {
	if support&SupportWindows == 0 {
		return peImageSet{}, support, nil
	}
	var peImages peImageSet
	effectiveSupport := support &^ SupportWindows
	for i := range payloads {
		if payloads[i].Arch != sys.AMD64 {
			continue
		}
		pe, ok, err := findPortableExecutable(&payloads[i])
		if err != nil {
			return peImageSet{}, support, err
		}
		if !ok {
			continue
		}
		if err := fixupPortableExecutable(payloads[i].ELF, pe, payloads[i].Offset-payloads[i].MinLoad); err != nil {
			return peImageSet{}, support, err
		}
		payloads[i].Image = append(payloads[i].Image[:0], payloads[i].ELF[payloads[i].MinLoad:payloads[i].MaxLoad]...)
		if payloads[i].MinLoad == 0 && payloads[i].MaxLoad == uint64(len(payloads[i].ELF)) {
			payloads[i].Image = append(payloads[i].Image[:0], payloads[i].ELF...)
		}
		effectiveSupport |= SupportWindows
		if peImages.eLfanew == 0 {
			headerSize := 24 + uint64(pe.sizeOfOptionalHeader) + uint64(pe.numberOfSections)*40
			if headerSize > uint64(len(payloads[i].Image)) || pe.offset > uint64(len(payloads[i].Image)) || pe.offset+headerSize > uint64(len(payloads[i].Image)) {
				return peImageSet{}, support, fmt.Errorf("portable executable header overflows %s payload image", archName(payloads[i].Arch))
			}
			peImages.eLfanew = dosPEHeaderOffset
			peImages.header = append(peImages.header[:0], payloads[i].Image[pe.offset:pe.offset+headerSize]...)
		}
	}
	if effectiveSupport&SupportWindows == 0 {
		for i := range payloads {
			if payloads[i].Arch != sys.AMD64 || len(payloads[i].PEHeader) == 0 || payloads[i].PELfanew == 0 {
				continue
			}
			peImages.eLfanew = payloads[i].PELfanew
			peImages.header = append(peImages.header[:0], payloads[i].PEHeader...)
			effectiveSupport |= SupportWindows
			break
		}
	}
	if effectiveSupport&SupportWindows == 0 {
		if strict {
			return peImageSet{}, support, fmt.Errorf("windows support requires an amd64 ELF defining valid ape_pe")
		}
		return peImageSet{}, effectiveSupport, nil
	}
	return peImages, effectiveSupport, nil
}

type portableExecutable struct {
	offset               uint64
	maxRawEnd            uint64
	sizeOfHeaders        uint32
	sizeOfImage          uint32
	sectionAlignment     uint32
	fileAlignment        uint32
	numberOfSections     uint16
	sizeOfOptionalHeader uint16
	numberOfRvaAndSizes  uint32
	sectionsOffset       uint64
}

func findPortableExecutable(p *payload) (portableExecutable, bool, error) {
	sym, ok, err := findELFSymbolInfo(p.ELF, "ape_pe")
	if err != nil {
		return portableExecutable{}, false, err
	}
	if !ok {
		return portableExecutable{}, false, nil
	}
	if sym.section >= uint16(elfSectionHeaderCount(p.ELF)) {
		return portableExecutable{}, false, fmt.Errorf("ape_pe symbol section is out of range")
	}
	sh, err := elfSectionHeader(p.ELF, int(sym.section))
	if err != nil {
		return portableExecutable{}, false, err
	}
	if sym.value < sh.addr {
		return portableExecutable{}, false, fmt.Errorf("ape_pe symbol address precedes its section")
	}
	offset := sym.value - sh.addr + sh.offset
	if offset > uint64(len(p.ELF)) || uint64(len(p.ELF))-offset < 24+112 {
		return portableExecutable{}, false, fmt.Errorf("ape_pe symbol headers corrupted")
	}
	pe, err := validatePortableExecutable(p.ELF, offset, p.Arch)
	if err != nil {
		return portableExecutable{}, false, err
	}
	return pe, true, nil
}

func validatePortableExecutable(image []byte, off uint64, arch sys.ArchFamily) (portableExecutable, error) {
	if off > uint64(len(image)) || uint64(len(image))-off < 24+112 {
		return portableExecutable{}, fmt.Errorf("PE header at %#x overflows image", off)
	}
	pe := image[off:]
	if !bytes.Equal(pe[:4], []byte{'P', 'E', 0, 0}) {
		return portableExecutable{}, fmt.Errorf("PE Signature must be 0x00004550")
	}
	machine := binary.LittleEndian.Uint16(pe[4:])
	if machine != peMachineForArch(arch) {
		return portableExecutable{}, fmt.Errorf("%s ape_pe has PE machine 0x%x", archName(arch), machine)
	}
	numberOfSections := binary.LittleEndian.Uint16(pe[6:])
	if numberOfSections == 0 {
		return portableExecutable{}, fmt.Errorf("PE NumberOfSections >= 1 must be the case")
	}
	sizeOfOptionalHeader := binary.LittleEndian.Uint16(pe[20:])
	characteristics := binary.LittleEndian.Uint16(pe[22:])
	if characteristics&peFileExecutableImage == 0 {
		return portableExecutable{}, fmt.Errorf("PE Characteristics must have executable bit set")
	}
	if characteristics&peFileDLL != 0 {
		return portableExecutable{}, fmt.Errorf("PE Characteristics can't have DLL bit set")
	}
	if binary.LittleEndian.Uint16(pe[24:]) != peOptionalHeader64 {
		return portableExecutable{}, fmt.Errorf("PE OptionalHeader Magic must be 0x020b")
	}
	if uint64(sizeOfOptionalHeader) < 112 || uint64(len(pe)) < 24+uint64(sizeOfOptionalHeader) {
		return portableExecutable{}, fmt.Errorf("PE SizeOfOptionalHeader too small")
	}
	opt := pe[24 : 24+sizeOfOptionalHeader]
	addressOfEntryPoint := binary.LittleEndian.Uint32(opt[16:])
	imageBase := binary.LittleEndian.Uint64(opt[24:])
	sectionAlignment := binary.LittleEndian.Uint32(opt[32:])
	fileAlignment := binary.LittleEndian.Uint32(opt[36:])
	sizeOfImage := binary.LittleEndian.Uint32(opt[56:])
	sizeOfHeaders := binary.LittleEndian.Uint32(opt[60:])
	subsystem := binary.LittleEndian.Uint16(opt[68:])
	sizeOfStackReserve := binary.LittleEndian.Uint64(opt[72:])
	sizeOfStackCommit := binary.LittleEndian.Uint64(opt[80:])
	sizeOfHeapReserve := binary.LittleEndian.Uint64(opt[88:])
	sizeOfHeapCommit := binary.LittleEndian.Uint64(opt[96:])
	numberOfRvaAndSizes := binary.LittleEndian.Uint32(opt[108:])
	if fileAlignment < 512 || fileAlignment > 65536 || !isPowerOfTwo32(fileAlignment) {
		return portableExecutable{}, fmt.Errorf("PE FileAlignment must be a power of two between 512 and 65536")
	}
	if !isPowerOfTwo32(sectionAlignment) {
		return portableExecutable{}, fmt.Errorf("PE SectionAlignment must be a power of two")
	}
	if sectionAlignment < fileAlignment {
		return portableExecutable{}, fmt.Errorf("PE SectionAlignment >= FileAlignment must be the case")
	}
	if sectionAlignment < pageSize4K && sectionAlignment != fileAlignment {
		return portableExecutable{}, fmt.Errorf("PE SectionAlignment must equal FileAlignment below page size")
	}
	if imageBase&65535 != 0 {
		return portableExecutable{}, fmt.Errorf("PE ImageBase must be multiple of 65536")
	}
	if imageBase > uint64(^uint32(0)) && characteristics&peFileLargeAddressAware == 0 {
		return portableExecutable{}, fmt.Errorf("PE requires IMAGE_FILE_LARGE_ADDRESS_AWARE if ImageBase > UINT32_MAX")
	}
	if subsystem != peSubsystemWindowsCUI && subsystem != peSubsystemWindowsGUI {
		return portableExecutable{}, fmt.Errorf("PE Subsystem must be Windows CUI or GUI")
	}
	if sizeOfImage%sectionAlignment != 0 {
		return portableExecutable{}, fmt.Errorf("PE SizeOfImage must be multiple of SectionAlignment")
	}
	if sizeOfHeaders%fileAlignment != 0 {
		return portableExecutable{}, fmt.Errorf("PE SizeOfHeaders must be multiple of FileAlignment")
	}
	if sizeOfHeaders > addressOfEntryPoint {
		return portableExecutable{}, fmt.Errorf("PE SizeOfHeaders <= AddressOfEntryPoint must be the case")
	}
	if sizeOfHeaders >= sizeOfImage {
		return portableExecutable{}, fmt.Errorf("PE SizeOfHeaders < SizeOfImage must be the case")
	}
	if sizeOfStackReserve>>32 != 0 || sizeOfStackCommit>>32 != 0 || sizeOfHeapReserve>>32 != 0 || sizeOfHeapCommit>>32 != 0 {
		return portableExecutable{}, fmt.Errorf("PE stack and heap commit/reserve sizes must fit in 32 bits")
	}
	if uint64(numberOfRvaAndSizes)*8+112 > uint64(sizeOfOptionalHeader) {
		return portableExecutable{}, fmt.Errorf("PE SizeOfOptionalHeader too small for data directories")
	}
	sectionsOffset := off + 24 + uint64(sizeOfOptionalHeader)
	sectionsEnd := sectionsOffset + uint64(numberOfSections)*40
	if sectionsEnd > uint64(len(image)) {
		return portableExecutable{}, fmt.Errorf("PE section table overflows image")
	}
	info := portableExecutable{
		offset:               off,
		maxRawEnd:            off + uint64(sizeOfHeaders),
		sizeOfHeaders:        sizeOfHeaders,
		sizeOfImage:          sizeOfImage,
		sectionAlignment:     sectionAlignment,
		fileAlignment:        fileAlignment,
		numberOfSections:     numberOfSections,
		sizeOfOptionalHeader: sizeOfOptionalHeader,
		numberOfRvaAndSizes:  numberOfRvaAndSizes,
		sectionsOffset:       sectionsOffset,
	}
	for i := 0; i < int(numberOfSections); i++ {
		sect := image[sectionsOffset+uint64(i)*40:]
		virtualAddress := binary.LittleEndian.Uint32(sect[12:])
		sizeOfRawData := binary.LittleEndian.Uint32(sect[16:])
		pointerToRawData := binary.LittleEndian.Uint32(sect[20:])
		characteristics := binary.LittleEndian.Uint32(sect[36:])
		if sizeOfRawData%fileAlignment != 0 {
			return portableExecutable{}, fmt.Errorf("PE SizeOfRawData must be multiple of FileAlignment")
		}
		if pointerToRawData%fileAlignment != 0 {
			return portableExecutable{}, fmt.Errorf("PE PointerToRawData must be multiple of FileAlignment")
		}
		if uint64(pointerToRawData) >= uint64(len(image)) || uint64(pointerToRawData)+uint64(sizeOfRawData) > uint64(len(image)) {
			return portableExecutable{}, fmt.Errorf("PE section raw data points outside image")
		}
		if end := uint64(pointerToRawData) + uint64(sizeOfRawData); end > info.maxRawEnd {
			info.maxRawEnd = end
		}
		if virtualAddress == 0 || virtualAddress%sectionAlignment != 0 {
			return portableExecutable{}, fmt.Errorf("PE section VirtualAddress must be nonzero and aligned")
		}
		if characteristics&(peSectionCNTCode|peSectionCNTInitialized|peSectionCNTUninitialized) == peSectionCNTUninitialized {
			if sizeOfRawData != 0 || pointerToRawData != 0 {
				return portableExecutable{}, fmt.Errorf("PE pure BSS section must not have raw data")
			}
		}
		if i == 0 {
			if virtualAddress < align32(sizeOfHeaders, sectionAlignment) {
				return portableExecutable{}, fmt.Errorf("PE first section must start at or after SizeOfHeaders")
			}
		} else {
			prev := image[sectionsOffset+uint64(i-1)*40:]
			prevVA := binary.LittleEndian.Uint32(prev[12:])
			prevVS := binary.LittleEndian.Uint32(prev[8:])
			prevEnd := prevVA + align32(prevVS, sectionAlignment)
			if virtualAddress < prevEnd {
				return portableExecutable{}, fmt.Errorf("PE sections must not overlap after SectionAlignment rounding")
			}
		}
	}
	return info, nil
}

func fixupPortableExecutable(image []byte, pe portableExecutable, fileSkew uint64) error {
	if fileSkew > uint64(^uint32(0)) {
		return fmt.Errorf("PE payload offset %#x is too large for e_lfanew", fileSkew)
	}
	if fileSkew%65536 != 0 {
		return fmt.Errorf("PE payload offset %#x must be 64 KiB aligned", fileSkew)
	}
	opt := image[pe.offset+24:]
	imageBase := binary.LittleEndian.Uint64(opt[24:])
	if imageBase < fileSkew {
		return fmt.Errorf("skewing PE ImageBase VA underflowed")
	}
	binary.LittleEndian.PutUint64(opt[24:], imageBase-fileSkew)
	add32 := func(off uint64, v uint64, what string) error {
		old := binary.LittleEndian.Uint32(image[off:])
		if uint64(old)+v > uint64(^uint32(0)) {
			return fmt.Errorf("skewing PE %s overflowed", what)
		}
		binary.LittleEndian.PutUint32(image[off:], old+uint32(v))
		return nil
	}
	if err := add32(pe.offset+24+16, fileSkew, "AddressOfEntryPoint RVA"); err != nil {
		return err
	}
	if err := add32(pe.offset+24+56, fileSkew, "SizeOfImage VSZ"); err != nil {
		return err
	}
	if err := add32(pe.offset+24+60, fileSkew, "SizeOfHeaders FSZ"); err != nil {
		return err
	}
	if err := fixupPEImports(image, pe, fileSkew); err != nil {
		return err
	}
	if err := fixupPEExceptions(image, pe, fileSkew); err != nil {
		return err
	}
	if err := fixupPEDataDirectories(image, pe, fileSkew); err != nil {
		return err
	}
	for i := 0; i < int(pe.numberOfSections); i++ {
		sect := pe.sectionsOffset + uint64(i)*40
		if err := add32(sect+12, fileSkew, "section VirtualAddress"); err != nil {
			return err
		}
		if err := add32(sect+20, fileSkew, "section PointerToRawData"); err != nil {
			return err
		}
	}
	return nil
}

func fixupPEDataDirectories(image []byte, pe portableExecutable, rvaSkew uint64) error {
	addRVA := func(off uint64, what string) error {
		old := binary.LittleEndian.Uint32(image[off:])
		if old == 0 {
			return nil
		}
		if uint64(old)+rvaSkew > uint64(^uint32(0)) {
			return fmt.Errorf("skewing PE %s overflowed", what)
		}
		binary.LittleEndian.PutUint32(image[off:], old+uint32(rvaSkew))
		return nil
	}
	base := pe.offset + 24 + 112
	limit := int(pe.numberOfRvaAndSizes)
	if limit > 16 {
		limit = 16
	}
	for i := 0; i < limit; i++ {
		if i == peImportDirectoryIndex || i == 4 {
			continue
		}
		if err := addRVA(base+uint64(i*8), fmt.Sprintf("data directory %d RVA", i)); err != nil {
			return err
		}
	}
	return nil
}

func fixupPEImports(image []byte, pe portableExecutable, rvaSkew uint64) error {
	if pe.numberOfRvaAndSizes <= peImportDirectoryIndex {
		return nil
	}
	dir := pe.offset + 24 + 112 + peImportDirectoryIndex*8
	virtualAddress := binary.LittleEndian.Uint32(image[dir:])
	size := binary.LittleEndian.Uint32(image[dir+4:])
	if size == 0 {
		return nil
	}
	idtOff, ok := peRVA(image, pe, virtualAddress)
	if !ok {
		return fmt.Errorf("couldn't resolve PE Import Directory Table RVA")
	}
	addRVA := func(off uint64, what string) error {
		old := binary.LittleEndian.Uint32(image[off:])
		if uint64(old)+rvaSkew > uint64(^uint32(0)) {
			return fmt.Errorf("skewing PE %s overflowed", what)
		}
		binary.LittleEndian.PutUint32(image[off:], old+uint32(rvaSkew))
		return nil
	}
	for desc := idtOff; ; desc += 20 {
		if desc+20 > uint64(len(image)) {
			return fmt.Errorf("PE Import Directory Table overflows image")
		}
		iltRVA := binary.LittleEndian.Uint32(image[desc:])
		if iltRVA == 0 {
			break
		}
		iatRVA := binary.LittleEndian.Uint32(image[desc+16:])
		for _, tableRVA := range []uint32{iltRVA, iatRVA} {
			tableOff, ok := peRVA(image, pe, tableRVA)
			if !ok {
				return fmt.Errorf("PE import thunk RVA didn't resolve to a section")
			}
			for item := tableOff; ; item += 8 {
				if item+8 > uint64(len(image)) {
					return fmt.Errorf("PE import thunk table overflows image")
				}
				thunk := binary.LittleEndian.Uint64(image[item:])
				if thunk == 0 {
					break
				}
				if thunk+rvaSkew < thunk {
					return fmt.Errorf("skewing PE import thunk overflowed")
				}
				binary.LittleEndian.PutUint64(image[item:], thunk+rvaSkew)
			}
		}
		if err := addRVA(desc+12, "IDT DllNameRva RVA"); err != nil {
			return err
		}
		if err := addRVA(desc, "IDT ImportLookupTable RVA"); err != nil {
			return err
		}
		if err := addRVA(desc+16, "IDT ImportAddressTable RVA"); err != nil {
			return err
		}
	}
	return addRVA(dir, "IMAGE_DIRECTORY_ENTRY_IMPORT RVA")
}

func fixupPEExceptions(image []byte, pe portableExecutable, rvaSkew uint64) error {
	const (
		peExceptionDirectoryIndex = 3
		runtimeFunctionSize       = 12
	)
	if pe.numberOfRvaAndSizes <= peExceptionDirectoryIndex {
		return nil
	}
	dir := pe.offset + 24 + 112 + peExceptionDirectoryIndex*8
	virtualAddress := binary.LittleEndian.Uint32(image[dir:])
	size := binary.LittleEndian.Uint32(image[dir+4:])
	if size == 0 {
		return nil
	}
	if size%runtimeFunctionSize != 0 {
		return fmt.Errorf("PE Exception Directory size %d is not a multiple of %d", size, runtimeFunctionSize)
	}
	tableOff, ok := peRVA(image, pe, virtualAddress)
	if !ok {
		return fmt.Errorf("couldn't resolve PE Exception Directory RVA")
	}
	addRVA := func(off uint64, what string) error {
		old := binary.LittleEndian.Uint32(image[off:])
		if old == 0 {
			return nil
		}
		if uint64(old)+rvaSkew > uint64(^uint32(0)) {
			return fmt.Errorf("skewing PE %s overflowed", what)
		}
		binary.LittleEndian.PutUint32(image[off:], old+uint32(rvaSkew))
		return nil
	}
	for item := tableOff; item < tableOff+uint64(size); item += runtimeFunctionSize {
		if item+runtimeFunctionSize > uint64(len(image)) {
			return fmt.Errorf("PE Exception Directory overflows image")
		}
		if err := addRVA(item, "RUNTIME_FUNCTION.BeginAddress RVA"); err != nil {
			return err
		}
		if err := addRVA(item+4, "RUNTIME_FUNCTION.EndAddress RVA"); err != nil {
			return err
		}
		if err := addRVA(item+8, "RUNTIME_FUNCTION.UnwindInfoAddress RVA"); err != nil {
			return err
		}
	}
	return nil
}

func peRVA(image []byte, pe portableExecutable, rva uint32) (uint64, bool) {
	for i := 0; i < int(pe.numberOfSections); i++ {
		sect := pe.sectionsOffset + uint64(i)*40
		virtualSize := binary.LittleEndian.Uint32(image[sect+8:])
		virtualAddress := binary.LittleEndian.Uint32(image[sect+12:])
		pointerToRawData := binary.LittleEndian.Uint32(image[sect+20:])
		if virtualAddress <= rva && rva < virtualAddress+virtualSize {
			off := uint64(pointerToRawData) + uint64(rva-virtualAddress)
			return off, off < uint64(len(image))
		}
	}
	return 0, false
}

func peMachineForArch(arch sys.ArchFamily) uint16 {
	if arch == sys.ARM64 {
		return peMachineARM64
	}
	return peMachineAMD64
}

func isPowerOfTwo32(x uint32) bool {
	return x != 0 && x&(x-1) == 0
}

func align32(x, a uint32) uint32 {
	return (x + a - 1) &^ (a - 1)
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

func findELFSymbolInfo(elfData []byte, name string) (elfSymbolInfo, bool, error) {
	shoff := binary.LittleEndian.Uint64(elfData[40:48])
	shentsize := int(binary.LittleEndian.Uint16(elfData[58:60]))
	shnum := int(binary.LittleEndian.Uint16(elfData[60:62]))
	if shoff == 0 || shentsize == 0 || shnum == 0 {
		return elfSymbolInfo{}, false, nil
	}
	for i := 0; i < shnum; i++ {
		off := int(shoff) + i*shentsize
		if off+64 > len(elfData) {
			return elfSymbolInfo{}, false, fmt.Errorf("ELF section header table overflows input")
		}
		if binary.LittleEndian.Uint32(elfData[off+4:off+8]) != elfSectionSymtab {
			continue
		}
		link := int(binary.LittleEndian.Uint32(elfData[off+40 : off+44]))
		if link < 0 || link >= shnum {
			continue
		}
		strtab, err := elfSectionHeader(elfData, link)
		if err != nil {
			return elfSymbolInfo{}, false, err
		}
		symOff := binary.LittleEndian.Uint64(elfData[off+24 : off+32])
		symSize := binary.LittleEndian.Uint64(elfData[off+32 : off+40])
		symEnt := binary.LittleEndian.Uint64(elfData[off+56 : off+64])
		if symEnt == 0 || symOff+symSize > uint64(len(elfData)) || strtab.offset+strtab.size > uint64(len(elfData)) {
			continue
		}
		for pos := symOff; pos+24 <= symOff+symSize; pos += symEnt {
			stName := binary.LittleEndian.Uint32(elfData[pos:])
			if uint64(stName) >= strtab.size {
				continue
			}
			symName := cstring(elfData[strtab.offset+uint64(stName) : strtab.offset+strtab.size])
			if symName == name {
				return elfSymbolInfo{
					value:   binary.LittleEndian.Uint64(elfData[pos+8:]),
					section: binary.LittleEndian.Uint16(elfData[pos+6:]),
				}, true, nil
			}
		}
	}
	return elfSymbolInfo{}, false, nil
}

func elfSectionHeaderCount(elfData []byte) int {
	if len(elfData) < 64 {
		return 0
	}
	return int(binary.LittleEndian.Uint16(elfData[60:62]))
}

func elfSectionHeader(elfData []byte, index int) (elfSectionInfo, error) {
	shoff := binary.LittleEndian.Uint64(elfData[40:48])
	shentsize := int(binary.LittleEndian.Uint16(elfData[58:60]))
	shnum := int(binary.LittleEndian.Uint16(elfData[60:62]))
	if index < 0 || index >= shnum || shoff == 0 || shentsize == 0 {
		return elfSectionInfo{}, fmt.Errorf("ELF section header %d is unavailable", index)
	}
	off := int(shoff) + index*shentsize
	if off+64 > len(elfData) {
		return elfSectionInfo{}, fmt.Errorf("ELF section header %d overflows input", index)
	}
	return elfSectionInfo{
		addr:   binary.LittleEndian.Uint64(elfData[off+16 : off+24]),
		offset: binary.LittleEndian.Uint64(elfData[off+24 : off+32]),
		size:   binary.LittleEndian.Uint64(elfData[off+32 : off+40]),
	}, nil
}

func findELFSectionByName(elfData []byte, name string) (elfSectionInfo, bool, error) {
	shoff := binary.LittleEndian.Uint64(elfData[40:48])
	shentsize := int(binary.LittleEndian.Uint16(elfData[58:60]))
	shnum := int(binary.LittleEndian.Uint16(elfData[60:62]))
	shstrndx := int(binary.LittleEndian.Uint16(elfData[62:64]))
	if shoff == 0 || shentsize == 0 || shnum == 0 || shstrndx <= 0 || shstrndx >= shnum {
		return elfSectionInfo{}, false, nil
	}
	shstr, err := elfSectionHeader(elfData, shstrndx)
	if err != nil {
		return elfSectionInfo{}, false, err
	}
	if shstr.offset+shstr.size > uint64(len(elfData)) {
		return elfSectionInfo{}, false, fmt.Errorf("ELF section name string table overflows input")
	}
	for i := 0; i < shnum; i++ {
		off := int(shoff) + i*shentsize
		if off+64 > len(elfData) {
			return elfSectionInfo{}, false, fmt.Errorf("ELF section header table overflows input")
		}
		nameOff := binary.LittleEndian.Uint32(elfData[off : off+4])
		if uint64(nameOff) >= shstr.size {
			continue
		}
		got := cstring(elfData[shstr.offset+uint64(nameOff) : shstr.offset+shstr.size])
		if got != name {
			continue
		}
		sh, err := elfSectionHeader(elfData, i)
		if err != nil {
			return elfSectionInfo{}, false, err
		}
		return sh, true, nil
	}
	return elfSectionInfo{}, false, nil
}

func collectZipAssetsFromELF(assets *[]ZipAsset, elfData []byte) error {
	if _, ok, err := findELFSectionByName(elfData, ".zip"); err != nil {
		// Inputs extracted from an existing APE are reconstructed from their
		// load image. Their section header metadata may still point at bytes
		// outside that image, which is fine for relinking the executable
		// payload but not useful for discovering optional ZIP assets. Treat
		// unavailable section metadata as "no embedded .zip"; callers that
		// combine APE files preserve real appended ZIP assets separately from
		// the original image.
		if isUnavailableELFSectionMetadata(err) {
			return nil
		}
		return err
	} else if !ok {
		return nil
	}
	return collectZipAssetsFromImage(assets, elfData)
}

func isUnavailableELFSectionMetadata(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "ELF section header") ||
		strings.Contains(msg, "ELF section name string table")
}

// ZipAssetsFromImage returns ZIP assets appended to image, if any. It is used
// by tooling that combines existing APE files and must not drop embedded
// resources that live after the payload images.
func ZipAssetsFromImage(image []byte) ([]ZipAsset, error) {
	var assets []ZipAsset
	if err := collectZipAssetsFromImage(&assets, image); err != nil {
		if bytes.Contains([]byte(err.Error()), []byte("zip eocd not found")) {
			return nil, nil
		}
		return nil, err
	}
	return assets, nil
}

func collectZipAssetsFromImage(assets *[]ZipAsset, image []byte) error {
	eocd, err := findZipEOCD(image)
	if err != nil {
		return err
	}
	disk := binary.LittleEndian.Uint16(image[eocd+4 : eocd+6])
	cdirDisk := binary.LittleEndian.Uint16(image[eocd+6 : eocd+8])
	diskRecords := binary.LittleEndian.Uint16(image[eocd+8 : eocd+10])
	records := binary.LittleEndian.Uint16(image[eocd+10 : eocd+12])
	cdirSize := uint64(binary.LittleEndian.Uint32(image[eocd+12 : eocd+16]))
	cdirOff := uint64(binary.LittleEndian.Uint32(image[eocd+16 : eocd+20]))
	if records == 0xffff || cdirSize == 0xffffffff || cdirOff == 0xffffffff {
		return fmt.Errorf("ZIP64 file format is not supported at link time")
	}
	if disk != 0 || cdirDisk != 0 || diskRecords != records {
		return fmt.Errorf("split ZIP archives are not supported at link time")
	}
	if cdirOff > uint64(len(image)) || cdirSize > uint64(len(image))-cdirOff {
		return fmt.Errorf("zip central directory size overlaps image eof")
	}
	pos := cdirOff
	stop := cdirOff + cdirSize
	for i := 0; i < int(records); i++ {
		asset, next, err := parseZipAsset(image, pos)
		if err != nil {
			return err
		}
		if asset.Name != ".symtab" {
			if err := appendZipAsset(assets, asset); err != nil {
				return err
			}
		}
		pos = next
		if pos > stop {
			return fmt.Errorf("zip central directory entry overlaps image eof")
		}
	}
	if pos != stop {
		return fmt.Errorf("zip central directory entry count does not match directory size")
	}
	return nil
}

func findZipEOCD(image []byte) (uint64, error) {
	if len(image) < zipEOCDMinSize {
		return 0, fmt.Errorf("zip eocd not found")
	}
	min := 0
	if len(image) > zipEOCDMinSize+zipMaxComment {
		min = len(image) - zipEOCDMinSize - zipMaxComment
	}
	for i := len(image) - zipEOCDMinSize; i >= min; i-- {
		if binary.LittleEndian.Uint32(image[i:i+4]) != zipEOCDMagic {
			continue
		}
		comment := int(binary.LittleEndian.Uint16(image[i+20 : i+22]))
		if i+zipEOCDMinSize+comment == len(image) {
			return uint64(i), nil
		}
	}
	return 0, fmt.Errorf("zip eocd not found in last 64kb of elf even though a .zip section exists")
}

func parseZipAsset(image []byte, cdirOff uint64) (ZipAsset, uint64, error) {
	if cdirOff+zipCentralMinSize > uint64(len(image)) {
		return ZipAsset{}, 0, fmt.Errorf("zip central directory entry overlaps image eof")
	}
	cfile := image[cdirOff:]
	if binary.LittleEndian.Uint32(cfile[0:4]) != zipCentralFileMagic {
		return ZipAsset{}, 0, fmt.Errorf("zip central directory entry magic corrupted")
	}
	nameLen := uint64(binary.LittleEndian.Uint16(cfile[28:30]))
	extraLen := uint64(binary.LittleEndian.Uint16(cfile[30:32]))
	commentLen := uint64(binary.LittleEndian.Uint16(cfile[32:34]))
	cfileSize := uint64(zipCentralMinSize) + nameLen + extraLen + commentLen
	if cdirOff+cfileSize > uint64(len(image)) {
		return ZipAsset{}, 0, fmt.Errorf("zip central directory entry overlaps image eof")
	}
	localOff32 := binary.LittleEndian.Uint32(cfile[42:46])
	if localOff32 == 0xffffffff ||
		binary.LittleEndian.Uint32(cfile[20:24]) == 0xffffffff ||
		binary.LittleEndian.Uint32(cfile[24:28]) == 0xffffffff {
		return ZipAsset{}, 0, fmt.Errorf("ZIP64 file format is not supported at link time")
	}
	localOff := uint64(localOff32)
	crc := binary.LittleEndian.Uint32(cfile[16:20])
	compressedSize := binary.LittleEndian.Uint32(cfile[20:24])
	localSize, err := zipLocalFileSize(image, localOff, compressedSize)
	if err != nil {
		return ZipAsset{}, 0, err
	}
	name := string(cfile[zipCentralMinSize : zipCentralMinSize+nameLen])
	central := append([]byte(nil), image[cdirOff:cdirOff+cfileSize]...)
	local := append([]byte(nil), image[localOff:localOff+localSize]...)
	return ZipAsset{Name: name, Local: local, Central: central, CRC32: crc, CompressedSize: compressedSize}, cdirOff + cfileSize, nil
}

func zipLocalFileSize(image []byte, localOff uint64, compressedSize uint32) (uint64, error) {
	if localOff+zipLocalMinSize > uint64(len(image)) {
		return 0, fmt.Errorf("zip local file header overlaps image eof")
	}
	lfile := image[localOff:]
	if binary.LittleEndian.Uint32(lfile[0:4]) != zipLocalFileMagic {
		return 0, fmt.Errorf("zip local file entry magic corrupted")
	}
	flags := binary.LittleEndian.Uint16(lfile[6:8])
	localCompressedSize := binary.LittleEndian.Uint32(lfile[18:22])
	localUncompressedSize := binary.LittleEndian.Uint32(lfile[22:26])
	if compressedSize == 0xffffffff || localCompressedSize == 0xffffffff || localUncompressedSize == 0xffffffff {
		return 0, fmt.Errorf("ZIP64 file format is not supported at link time")
	}
	nameLen := uint64(binary.LittleEndian.Uint16(lfile[26:28]))
	extraLen := uint64(binary.LittleEndian.Uint16(lfile[28:30]))
	size := uint64(zipLocalMinSize) + nameLen + extraLen + uint64(compressedSize)
	if flags&zipFlagDataDesc != 0 {
		desc, err := zipDataDescriptorSize(image, localOff+size)
		if err != nil {
			return 0, err
		}
		size += desc
	}
	if localOff+size > uint64(len(image)) {
		return 0, fmt.Errorf("zip local file content overlaps image eof")
	}
	return size, nil
}

func zipDataDescriptorSize(image []byte, off uint64) (uint64, error) {
	if off+12 > uint64(len(image)) {
		return 0, fmt.Errorf("zip data descriptor overlaps image eof")
	}
	if binary.LittleEndian.Uint32(image[off:off+4]) == zipDataDescMagic {
		if off+16 > uint64(len(image)) {
			return 0, fmt.Errorf("zip data descriptor overlaps image eof")
		}
		return 16, nil
	}
	return 12, nil
}

func appendZipAsset(assets *[]ZipAsset, asset ZipAsset) error {
	for _, existing := range *assets {
		if existing.Name != asset.Name {
			continue
		}
		if zipAssetContentEqual(existing, asset) {
			return nil
		}
		return fmt.Errorf("multiple ELF files define assets at the same ZIP path with different content: %s", asset.Name)
	}
	if len(*assets) >= zipMaxEntries {
		return fmt.Errorf("fat binary has >65534 zip assets")
	}
	*assets = append(*assets, asset)
	return nil
}

func zipAssetContentEqual(a, b ZipAsset) bool {
	return a.CRC32 == b.CRC32 &&
		a.CompressedSize == b.CompressedSize &&
		bytes.Equal(zipLocalPayload(a), zipLocalPayload(b))
}

func zipLocalPayload(asset ZipAsset) []byte {
	nameLen := int(binary.LittleEndian.Uint16(asset.Local[26:28]))
	extraLen := int(binary.LittleEndian.Uint16(asset.Local[28:30]))
	start := zipLocalMinSize + nameLen + extraLen
	size := int(asset.CompressedSize)
	if start > len(asset.Local) || start+size > len(asset.Local) {
		return nil
	}
	return asset.Local[start : start+size]
}

// PrintfELFHeader is an ELF header decoded from a shell printf statement in an
// APE prologue. APE loaders and assimilate-compatible tools use these headers
// to select the native payload from fat binaries.
type PrintfELFHeader struct {
	Offset  int
	Machine uint16
	Phoff   uint64
	Phnum   uint16
	Raw     [64]byte
}

// InputFromImage returns an APE builder input from either a raw ELF image or a
// single-architecture APE image produced by this package.
func InputFromImage(image []byte) (Input, error) {
	if len(image) >= 4 && string(image[:4]) == elfMagic {
		arch, err := archFromELFMachine(binary.LittleEndian.Uint16(image[18:20]))
		if err != nil {
			return Input{}, err
		}
		return Input{ELF: append([]byte(nil), image...), Arch: arch}, nil
	}
	inputs, err := InputsFromAPE(image)
	if err != nil {
		return Input{}, err
	}
	if len(inputs) != 1 {
		return Input{}, fmt.Errorf("APE image contains %d ELF payloads; expected exactly one", len(inputs))
	}
	return inputs[0], nil
}

// InputsFromAPE extracts linker payload ELFs from an APE image by following the
// printf ELF headers in the prologue and their final program header offsets.
func InputsFromAPE(image []byte) ([]Input, error) {
	headers := FindPrintfELFHeaders(image)
	if len(headers) == 0 {
		return nil, fmt.Errorf("APE image has no printf ELF headers")
	}
	inputs := make([]Input, 0, len(headers))
	seen := make(map[uint64]bool)
	for _, h := range headers {
		arch, err := archFromELFMachine(h.Machine)
		if err != nil {
			return nil, err
		}
		start, end, err := apePayloadRange(image, h)
		if err != nil {
			return nil, err
		}
		if seen[start] {
			continue
		}
		seen[start] = true
		elfData := append([]byte(nil), image[start:end]...)
		normalizeExtractedELFOffsets(elfData, start)
		input := Input{
			ELF:  elfData,
			Arch: arch,
		}
		if arch == sys.AMD64 {
			input.PELfanew, input.PEHeader, _ = clonedPEHeaderFromAPE(image)
		}
		inputs = append(inputs, input)
	}
	return inputs, nil
}

func clonedPEHeaderFromAPE(image []byte) (uint32, []byte, error) {
	if len(image) < dosELfanewOffset+4 || !bytes.HasPrefix(image, []byte("MZ")) {
		return 0, nil, nil
	}
	eLfanew := binary.LittleEndian.Uint32(image[dosELfanewOffset:])
	if eLfanew == 0 || uint64(eLfanew) > uint64(len(image)) || uint64(len(image))-uint64(eLfanew) < 24+112 {
		return 0, nil, nil
	}
	pe := image[eLfanew:]
	if !bytes.Equal(pe[:4], []byte{'P', 'E', 0, 0}) {
		return 0, nil, nil
	}
	if binary.LittleEndian.Uint16(pe[4:]) != peMachineAMD64 {
		return 0, nil, nil
	}
	numberOfSections := binary.LittleEndian.Uint16(pe[6:])
	sizeOfOptionalHeader := binary.LittleEndian.Uint16(pe[20:])
	headerSize := 24 + uint64(sizeOfOptionalHeader) + uint64(numberOfSections)*40
	if headerSize < 24+112 || uint64(eLfanew)+headerSize > uint64(len(image)) {
		return 0, nil, fmt.Errorf("APE PE header overflows image")
	}
	return eLfanew, append([]byte(nil), image[eLfanew:uint64(eLfanew)+headerSize]...), nil
}

func archFromELFMachine(machine uint16) (sys.ArchFamily, error) {
	switch machine {
	case elfMachineARM64:
		return sys.ARM64, nil
	case elfMachineAMD64:
		return sys.AMD64, nil
	default:
		return sys.ArchFamily(0), fmt.Errorf("unsupported ELF machine 0x%x", machine)
	}
}

func apePayloadRange(image []byte, h PrintfELFHeader) (uint64, uint64, error) {
	if h.Phoff < 64 || h.Phoff > uint64(len(image)) {
		return 0, 0, fmt.Errorf("APE printf ELF header has invalid e_phoff %#x", h.Phoff)
	}
	phentsize := uint64(binary.LittleEndian.Uint16(h.Raw[54:56]))
	if phentsize == 0 {
		return 0, 0, fmt.Errorf("APE printf ELF header has invalid e_phentsize")
	}
	phsize := uint64(h.Phnum) * phentsize
	if phsize/phentsize != uint64(h.Phnum) || h.Phoff+phsize > uint64(len(image)) {
		return 0, 0, fmt.Errorf("APE program header table overflows image")
	}
	var start uint64
	var end uint64
	foundLoad := false
	for i := uint16(0); i < h.Phnum; i++ {
		phoff := h.Phoff + uint64(i)*phentsize
		if phoff+56 > uint64(len(image)) {
			return 0, 0, fmt.Errorf("APE program header table overflows image")
		}
		phdr := image[phoff : phoff+56]
		if binary.LittleEndian.Uint32(phdr[0:4]) != 1 {
			continue
		}
		pOffset := binary.LittleEndian.Uint64(phdr[8:16])
		pFilesz := binary.LittleEndian.Uint64(phdr[32:40])
		if !foundLoad || pOffset < start {
			start = pOffset
		}
		if pOffset+pFilesz > end {
			end = pOffset + pFilesz
		}
		foundLoad = true
	}
	if !foundLoad {
		return 0, 0, fmt.Errorf("APE payload has no PT_LOAD segments")
	}
	if start+64 > uint64(len(image)) || end > uint64(len(image)) {
		return 0, 0, fmt.Errorf("APE payload load image overflows APE")
	}
	if start+64 > uint64(len(image)) || string(image[start:start+4]) != elfMagic {
		return 0, 0, fmt.Errorf("APE payload at %#x is not an ELF image", start)
	}
	return start, end, nil
}

func normalizeExtractedELFOffsets(elfData []byte, skew uint64) {
	if len(elfData) < 64 {
		return
	}
	normalizeExtractedELFSections(elfData)
	phoff := binary.LittleEndian.Uint64(elfData[32:40])
	if phoff >= skew {
		binary.LittleEndian.PutUint64(elfData[32:40], phoff-skew)
	}
	phoff = binary.LittleEndian.Uint64(elfData[32:40])
	phnum := binary.LittleEndian.Uint16(elfData[56:58])
	phentsize := int(binary.LittleEndian.Uint16(elfData[54:56]))
	if phentsize == 0 {
		return
	}
	for i := 0; i < int(phnum); i++ {
		off := int(phoff) + i*phentsize
		if off+56 > len(elfData) {
			return
		}
		pOffset := binary.LittleEndian.Uint64(elfData[off+8 : off+16])
		pFilesz := binary.LittleEndian.Uint64(elfData[off+32 : off+40])
		if pFilesz != 0 && pOffset >= skew {
			binary.LittleEndian.PutUint64(elfData[off+8:off+16], pOffset-skew)
			pOffset -= skew
		}
	}
}

func normalizeExtractedELFSections(elfData []byte) {
	shoff := binary.LittleEndian.Uint64(elfData[40:48])
	shentsize := uint64(binary.LittleEndian.Uint16(elfData[58:60]))
	shnum := uint64(binary.LittleEndian.Uint16(elfData[60:62]))
	shstrndx := uint64(binary.LittleEndian.Uint16(elfData[62:64]))
	if shoff == 0 || shentsize == 0 || shnum == 0 {
		return
	}
	if shentsize < 64 || shnum > (^uint64(0)-shoff)/shentsize || shoff+shnum*shentsize > uint64(len(elfData)) {
		clearELFSectionTable(elfData)
		return
	}
	if shstrndx == 0 || shstrndx >= shnum {
		return
	}
	shstrOff := shoff + shstrndx*shentsize
	shstrDataOff := binary.LittleEndian.Uint64(elfData[shstrOff+24 : shstrOff+32])
	shstrSize := binary.LittleEndian.Uint64(elfData[shstrOff+32 : shstrOff+40])
	if shstrDataOff > uint64(len(elfData)) || shstrSize > uint64(len(elfData))-shstrDataOff {
		clearELFSectionTable(elfData)
	}
}

func clearELFSectionTable(elfData []byte) {
	binary.LittleEndian.PutUint64(elfData[40:48], 0) // e_shoff
	binary.LittleEndian.PutUint16(elfData[58:60], 0) // e_shentsize
	binary.LittleEndian.PutUint16(elfData[60:62], 0) // e_shnum
	binary.LittleEndian.PutUint16(elfData[62:64], 0) // e_shstrndx
}

// FindPrintfELFHeaders decodes all printf-embedded ELF headers in the first
// 8192 bytes of image, matching the parser behavior documented by APE and used
// by Cosmopolitan assimilate.
func FindPrintfELFHeaders(image []byte) []PrintfELFHeader {
	limit := len(image)
	if limit > 8192 {
		limit = 8192
	}
	var headers []PrintfELFHeader
	for i := 0; i+8 <= limit; i++ {
		if !bytes.Equal(image[i:i+8], []byte("printf '")) {
			continue
		}
		var raw [64]byte
		n := 0
		for j := i + 8; j < limit && n <= len(raw); {
			c := image[j]
			j++
			if c == '\'' {
				break
			}
			if c == '\\' && j < limit && image[j] >= '0' && image[j] <= '7' {
				c = image[j] - '0'
				j++
				if j < limit && image[j] >= '0' && image[j] <= '7' {
					c = c*8 + image[j] - '0'
					j++
					if j < limit && image[j] >= '0' && image[j] <= '7' {
						c = c*8 + image[j] - '0'
						j++
					}
				}
			}
			if n < len(raw) {
				raw[n] = c
			}
			n++
		}
		if n != len(raw) || string(raw[0:4]) != elfMagic || raw[4] == 1 {
			continue
		}
		headers = append(headers, PrintfELFHeader{
			Offset:  i,
			Machine: binary.LittleEndian.Uint16(raw[18:20]),
			Phoff:   binary.LittleEndian.Uint64(raw[32:40]),
			Phnum:   binary.LittleEndian.Uint16(raw[56:58]),
			Raw:     raw,
		})
	}
	return headers
}

// DDSpan describes a simple dd extraction/memmove range from an APE script.
type DDSpan struct {
	Offset uint64
	Size   uint64
	BS     uint64
	Skip   uint64
	Count  uint64
}

// PrologueInfo summarizes the APE shell prologue and embedded support data.
type PrologueInfo struct {
	Magic              string
	ShellOffset        int
	PrintfELFHeaders   []PrintfELFHeader
	DDSpans            []DDSpan
	LoaderCacheVersion string
	HasCustomShell     bool
}

// Inspect returns structured information about an APE-like image.
func Inspect(image []byte) (PrologueInfo, error) {
	var info PrologueInfo
	if len(image) >= 8 {
		info.Magic = string(image[:8])
	}
	if off, ok := FindShellScriptOffset(image); ok {
		info.ShellOffset = off
	} else {
		return info, fmt.Errorf("missing APE shell script")
	}
	limit := len(image)
	if limit > HeaderSize {
		limit = HeaderSize
	}
	info.PrintfELFHeaders = FindPrintfELFHeaders(image)
	info.DDSpans = ParseDDSpans(image[:limit])
	info.LoaderCacheVersion = apeCacheVersion
	info.HasCustomShell = bytes.Contains(image[info.ShellOffset:limit], []byte("# custom shell code\n"))
	return info, nil
}

// DumpPrologue returns the textual shell prologue region for debugging tools.
func DumpPrologue(image []byte) ([]byte, error) {
	off, ok := FindShellScriptOffset(image)
	if !ok {
		return nil, fmt.Errorf("missing APE shell script")
	}
	limit := len(image)
	if limit > HeaderSize {
		limit = HeaderSize
	}
	return bytes.TrimRight(image[off:limit], "\n\x00"), nil
}

// ParseDDSpans finds dd commands whose bs/skip/count arguments use the modern
// deterministic format generated by this package.
func ParseDDSpans(script []byte) []DDSpan {
	var spans []DDSpan
	for _, line := range bytes.Split(script, []byte{'\n'}) {
		bs, okBS := parseDDArg(line, "bs=")
		skip, okSkip := parseDDArg(line, "skip=")
		count, okCount := parseDDArg(line, "count=")
		if !okBS || !okSkip || !okCount {
			continue
		}
		spans = append(spans, DDSpan{
			Offset: skip * bs,
			Size:   count * bs,
			BS:     bs,
			Skip:   skip,
			Count:  count,
		})
	}
	return spans
}

func parseDDArg(line []byte, name string) (uint64, bool) {
	i := bytes.Index(line, []byte(name))
	if i < 0 {
		return 0, false
	}
	i += len(name)
	for i < len(line) && (line[i] == '"' || line[i] == '\'' || line[i] == ' ') {
		i++
	}
	start := i
	var n uint64
	for i < len(line) && line[i] >= '0' && line[i] <= '9' {
		n = n*10 + uint64(line[i]-'0')
		i++
	}
	return n, i > start
}

// FindShellScriptOffset returns the offset immediately after the historical
// APE shell marker used by assimilate to skip the MZ/DOS prologue.
func FindShellScriptOffset(image []byte) (int, bool) {
	limit := len(image)
	if limit > 4096 {
		limit = 4096
	}
	if i := bytes.Index(image[:limit], []byte("'\n#'\"\n")); i >= 0 {
		return skipShellBlankLines(image, i+len("'\n#'\"\n")), true
	}
	if i := bytes.Index(image[:limit], []byte("#'\"\n")); i >= 0 {
		return skipShellBlankLines(image, i+len("#'\"\n")), true
	}
	return 0, false
}

func skipShellBlankLines(image []byte, off int) int {
	for off < len(image) && image[off] == '\n' {
		off++
	}
	return off
}

// EmitDynRela scans non-executable PT_LOAD segments for absolute pointers and
// generates R_X86_64_RELATIVE entries in .rela.dyn.
func EmitDynRela(elfData []byte) []byte {
	if len(elfData) < 64 || string(elfData[0:4]) != elfMagic {
		return elfData
	}

	const (
		dynTagNull  = 0
		dynTagRela  = 7
		dynTagRelaS = 8
		dynTagRelaE = 9
		dynEnt      = 16
		relaEnt     = 24
		ptNull      = 0
		ptLoad      = 1
		ptDynamic   = 2
		pfX         = 1
		pfR         = 4
		pfRW        = 6
		pageSize    = uint64(4096)
	)

	ePhoff := binary.LittleEndian.Uint64(elfData[32:40])
	ePhnum := binary.LittleEndian.Uint16(elfData[56:58])
	ePhentsize := int(binary.LittleEndian.Uint16(elfData[54:56]))
	if elfHasRelativeRelaDynamic(elfData, ePhoff, ePhnum, ePhentsize) {
		return elfData
	}
	virtmin := uint64(^uint64(0))
	virtmax := uint64(0)

	type segment struct {
		vaddr, memsz, offset, filesz uint64
		flags                        uint32
	}
	var segs []segment
	for i := 0; i < int(ePhnum); i++ {
		off := int(ePhoff) + i*ePhentsize
		if binary.LittleEndian.Uint32(elfData[off:]) != ptLoad {
			continue
		}
		pVaddr := binary.LittleEndian.Uint64(elfData[off+16:])
		pMemsz := binary.LittleEndian.Uint64(elfData[off+40:])
		pOffset := binary.LittleEndian.Uint64(elfData[off+8:])
		pFilesz := binary.LittleEndian.Uint64(elfData[off+32:])
		pFlags := binary.LittleEndian.Uint32(elfData[off+4:])
		segs = append(segs, segment{pVaddr, pMemsz, pOffset, pFilesz, pFlags})
		if pVaddr < virtmin {
			virtmin = pVaddr
		}
		if pVaddr+pMemsz > virtmax {
			virtmax = pVaddr + pMemsz
		}
	}
	if virtmin >= virtmax {
		return elfData
	}

	type relocEntry struct {
		offset, addend uint64
	}
	var entries []relocEntry
	for _, s := range segs {
		if s.flags&pfR == 0 || s.flags&pfX != 0 {
			continue
		}
		for j := uint64(0); j+8 <= s.filesz; j += 8 {
			fileOff := int(s.offset) + int(j)
			if fileOff+8 > len(elfData) {
				continue
			}
			val := binary.LittleEndian.Uint64(elfData[fileOff:])
			vaddr := s.vaddr + j
			if val >= virtmin && val <= virtmax {
				entries = append(entries, relocEntry{vaddr, val})
			}
		}
	}
	if len(entries) == 0 {
		return elfData
	}

	relaBuf := make([]byte, 0, len(entries)*relaEnt)
	for _, e := range entries {
		relaBuf = binary.LittleEndian.AppendUint64(relaBuf, e.offset)
		relaBuf = binary.LittleEndian.AppendUint64(relaBuf, 8) // R_X86_64_RELATIVE
		relaBuf = binary.LittleEndian.AppendUint64(relaBuf, e.addend)
	}
	relaLen := uint64(len(relaBuf))
	dynEntTotal := uint64(4) * dynEnt
	segSize := relaLen + dynEntTotal
	segSizeAligned := (segSize + pageSize - 1) &^ (pageSize - 1)
	segFileOffset := (uint64(len(elfData)) + pageSize - 1) &^ (pageSize - 1)
	segVaddr := (virtmax + pageSize - 1) &^ (pageSize - 1)
	relaVaddr := segVaddr
	dynVaddr := segVaddr + relaLen

	segTotal := segSizeAligned + (segFileOffset - uint64(len(elfData)))
	newData := make([]byte, 0, int(segFileOffset)+int(segTotal))
	newData = append(newData, elfData...)
	for uint64(len(newData)) < segFileOffset {
		newData = append(newData, 0)
	}
	newData = append(newData, relaBuf...)

	writeDyn := func(tag, val uint64) {
		newData = binary.LittleEndian.AppendUint64(newData, tag)
		newData = binary.LittleEndian.AppendUint64(newData, val)
	}
	writeDyn(dynTagRela, relaVaddr)
	writeDyn(dynTagRelaS, relaLen)
	writeDyn(dynTagRelaE, relaEnt)
	writeDyn(dynTagNull, 0)
	for uint64(len(newData)) < segFileOffset+segSizeAligned {
		newData = append(newData, 0)
	}

	for i := 0; i < int(ePhnum); i++ {
		off := int(ePhoff) + i*ePhentsize
		if binary.LittleEndian.Uint32(newData[off:]) == ptDynamic {
			binary.LittleEndian.PutUint32(newData[off:], ptNull)
			break
		}
	}

	loadPhdr := make([]byte, 56)
	binary.LittleEndian.PutUint32(loadPhdr[0:], ptLoad)
	binary.LittleEndian.PutUint32(loadPhdr[4:], pfR)
	binary.LittleEndian.PutUint64(loadPhdr[8:], segFileOffset)
	binary.LittleEndian.PutUint64(loadPhdr[16:], segVaddr)
	binary.LittleEndian.PutUint64(loadPhdr[32:], segSize)
	binary.LittleEndian.PutUint64(loadPhdr[40:], segSize)

	dynPhdr := make([]byte, 56)
	binary.LittleEndian.PutUint32(dynPhdr[0:], ptDynamic)
	binary.LittleEndian.PutUint32(dynPhdr[4:], pfRW)
	binary.LittleEndian.PutUint64(dynPhdr[8:], segFileOffset+relaLen)
	binary.LittleEndian.PutUint64(dynPhdr[16:], dynVaddr)
	binary.LittleEndian.PutUint64(dynPhdr[32:], dynEntTotal)
	binary.LittleEndian.PutUint64(dynPhdr[40:], dynEntTotal)

	insertPos := int(ePhoff) + int(ePhnum)*ePhentsize
	needed := insertPos + 2*ePhentsize
	if needed > len(newData) {
		newData = append(newData, make([]byte, needed-len(newData))...)
	}
	copy(newData[insertPos:], loadPhdr)
	copy(newData[insertPos+ePhentsize:], dynPhdr)
	binary.LittleEndian.PutUint16(newData[56:58], ePhnum+2)
	return newData
}

func elfHasRelativeRelaDynamic(elfData []byte, ePhoff uint64, ePhnum uint16, ePhentsize int) bool {
	const (
		dynTagNull  = 0
		dynTagRela  = 7
		dynTagRelaS = 8
		dynTagRelaE = 9
		dynEnt      = 16
		ptDynamic   = 2
	)
	if ePhentsize == 0 {
		return false
	}
	for i := 0; i < int(ePhnum); i++ {
		off := int(ePhoff) + i*ePhentsize
		if off+56 > len(elfData) || binary.LittleEndian.Uint32(elfData[off:]) != ptDynamic {
			continue
		}
		dynOff := binary.LittleEndian.Uint64(elfData[off+8:])
		dynSize := binary.LittleEndian.Uint64(elfData[off+32:])
		if dynOff > uint64(len(elfData)) || dynSize > uint64(len(elfData))-dynOff {
			continue
		}
		var hasRela, hasRelaSize, hasRelaEnt bool
		for pos := dynOff; pos+dynEnt <= dynOff+dynSize; pos += dynEnt {
			tag := binary.LittleEndian.Uint64(elfData[pos:])
			switch tag {
			case dynTagNull:
				return hasRela && hasRelaSize && hasRelaEnt
			case dynTagRela:
				hasRela = true
			case dynTagRelaS:
				hasRelaSize = binary.LittleEndian.Uint64(elfData[pos+8:]) != 0
			case dynTagRelaE:
				hasRelaEnt = binary.LittleEndian.Uint64(elfData[pos+8:]) == 24
			}
		}
		if hasRela && hasRelaSize && hasRelaEnt {
			return true
		}
	}
	return false
}

func makeAPEHeader(payloads []payload, loaders DarwinLoaders, unix UnixLoaders, support SupportVector, debugMagic bool, customShell string, peImage peImageSet) ([]byte, error) {
	if err := validatePayloads(payloads); err != nil {
		return nil, err
	}
	header := make([]byte, HeaderSize)
	heredoc := apeHeredoc(payloads, loaders, support, debugMagic, customShell)
	if err := validateHeredoc(heredoc, customShell); err != nil {
		return nil, err
	}

	scriptOffset := writeAPEPrefix(header, support, heredoc, debugMagic, peImage.eLfanew)
	scriptBytes := makeAPEShellScript(payloads, loaders, unix, support, heredoc, customShell)
	if len(scriptBytes) > HeaderSize-scriptOffset {
		return nil, fmt.Errorf("APE shell script too large: %d bytes", len(scriptBytes))
	}
	if support&SupportWindows == 0 {
		for i := 0; i < scriptOffset; i++ {
			if header[i] == 0 {
				header[i] = '\n'
			}
		}
	}
	copy(header[scriptOffset:], scriptBytes)

	scriptEnd := scriptOffset + len(scriptBytes)

	loaderBlobs := []loaderBlob{
		{placeholder: "LOADER_AMD64_OFFSET", data: loaders.AMD64},
		{placeholder: "LOADER_ARM64_OFFSET", data: loaders.ARM64},
		{placeholder: "LOADER_UNIX_AMD64_OFFSET", data: unix.AMD64},
		{placeholder: "LOADER_UNIX_ARM64_OFFSET", data: unix.ARM64},
	}
	nextLoaderOffset := scriptEnd
	for i := range loaderBlobs {
		if len(loaderBlobs[i].data) == 0 {
			continue
		}
		nextLoaderOffset = alignInt(nextLoaderOffset, apeBlobAlignment)
		if nextLoaderOffset+len(loaderBlobs[i].data) > HeaderSize {
			return nil, fmt.Errorf("APE loaders too large to fit in header")
		}
		loaderBlobs[i].offset = nextLoaderOffset
		copy(header[nextLoaderOffset:], loaderBlobs[i].data)
		nextLoaderOffset += len(loaderBlobs[i].data)
	}

	for _, blob := range loaderBlobs {
		if len(blob.data) != 0 {
			patchDecimalPlaceholder(header[scriptOffset:scriptEnd], blob.placeholder, blob.offset)
		}
	}
	if len(peImage.header) != 0 {
		if peImage.eLfanew == 0 {
			return nil, fmt.Errorf("missing e_lfanew for cloned PE header")
		}
		if int(peImage.eLfanew)+len(peImage.header) > len(header) {
			return nil, fmt.Errorf("cloned PE header exceeds reserved APE header")
		}
		copy(header[peImage.eLfanew:], peImage.header)
	}
	if scriptOffset > 0 {
		header[scriptOffset-1] = '\n'
	}
	padAPEHeader(header, scriptEnd, HeaderSize, reservedHeaderRanges(loaderBlobs))
	return header, nil
}

func alignInt(x, a int) int {
	return (x + a - 1) &^ (a - 1)
}

func patchDecimalPlaceholder(buf []byte, name string, value int) int {
	placeholder := []byte(name)
	valueBytes := []byte(fmt.Sprintf("%d", value))
	count := 0
	for i := 0; i <= len(buf)-len(placeholder); i++ {
		if bytes.Equal(buf[i:i+len(placeholder)], placeholder) {
			copy(buf[i:], valueBytes)
			for j := len(valueBytes); j < len(placeholder); j++ {
				buf[i+j] = ' '
			}
			count++
		}
	}
	return count
}

func reservedHeaderRanges(loaders []loaderBlob) []reservedRange {
	var ranges []reservedRange
	for _, blob := range loaders {
		if blob.offset > 0 && len(blob.data) > 0 {
			ranges = append(ranges, reservedRange{start: blob.offset, end: blob.offset + len(blob.data)})
		}
	}
	return ranges
}

func padAPEHeader(header []byte, start, end int, reserved []reservedRange) {
	if end > len(header) {
		end = len(header)
	}
	for i := start; i < end; i++ {
		if inReservedRange(i, reserved) {
			continue
		}
		if header[i] == 0 {
			header[i] = '\n'
		}
	}
}

func inReservedRange(off int, reserved []reservedRange) bool {
	for _, r := range reserved {
		if off >= r.start && off < r.end {
			return true
		}
	}
	return false
}

func makeAPEShellScript(payloads []payload, loaders DarwinLoaders, unix UnixLoaders, support SupportVector, heredoc, customShell string) []byte {
	var script shellBuilder
	writeShellMarker(&script, heredoc)
	writeCustomShell(&script, customShell)
	writePrintfELFHeaderVariables(&script, payloads, unix)
	writeShellPreamble(&script, loaders)
	if support&SupportUnix != 0 {
		writeUnixPayloadDispatch(&script, payloads, unix, "Linux*")
	}
	if support&SupportXNU != 0 {
		writeDarwinDispatch(&script, payloads, loaders)
	}
	if support&SupportUnix != 0 {
		writeUnixPayloadDispatch(&script, payloads, unix, "FreeBSD*|OpenBSD*|NetBSD*")
	}
	writeShellFailure(&script)
	return script.Bytes()
}

func writeShellMarker(script *shellBuilder, heredoc string) {
	script.line(heredoc)
	// Historical APE tools, including Cosmopolitan assimilate, scan for this
	// marker to find where the shell script starts after the DOS/MZ prologue.
	script.line("#'\"")
	script.WriteByte('\n')
}

func writeCustomShell(script *shellBuilder, customShell string) {
	if customShell == "" {
		return
	}
	script.line("# custom shell code")
	script.WriteString(customShell)
	if customShell[len(customShell)-1] != '\n' {
		script.WriteByte('\n')
	}
}

func writePrintfELFHeaderVariables(script *shellBuilder, payloads []payload, unix UnixLoaders) {
	for _, p := range payloads {
		fmt.Fprintf(script, "e_%s='", archName(p.Arch))
		writePrintfELFHeaderOctal(script, p)
		script.WriteString("'\n")
		script.WriteString("printf '")
		writePrintfELFHeaderOctal(script, p)
		script.WriteString("' >/dev/null 2>&1\n")
		if loader := unixLoaderForArch(unix, p.Arch); len(loader) != 0 {
			fmt.Fprintf(script, "l_%s='%s'\n", archName(p.Arch), shellSingleQuote(loaderCacheName(archName(p.Arch), loader)))
			fmt.Fprintf(script, "n_%s='%d'\n", archName(p.Arch), len(loader))
		}
	}
}

func unixLoaderForArch(loaders UnixLoaders, arch sys.ArchFamily) []byte {
	if arch == sys.ARM64 {
		return loaders.ARM64
	}
	return loaders.AMD64
}

func writeShellPreamble(script *shellBuilder, loaders DarwinLoaders) {
	script.line("o=${0:-$PWD/a.out}")
	script.line("case \"$o\" in */*) ;; *) q=$(command -v \"$o\" 2>/dev/null) && o=$q ;; esac")
	script.line("case \"$o\" in /*) ;; *) d=${o%/*}; b=${o##*/}; [ \"$d\" = \"$o\" ] && d=.; q=$(cd \"$d\" 2>/dev/null && pwd -P) && o=$q/$b ;; esac")
	script.line("m=$(uname -m 2>/dev/null) || m=x86_64")
	script.line("k=$(uname -s 2>/dev/null) || k=unknown")
	// Cosmo payloads are static PIE (ET_DYN) carrying PT_INTERP and
	// PT_DYNAMIC, which the canonical Cosmopolitan ape loader rejects.
	// Never delegate to a system "ape"; the bundled Unix loader is
	// extracted by the dispatch below and accepts PIE.
	if hasDarwinLoader(loaders) {
		script.line("t=\"${TMPDIR:-${HOME:-.}}/.ape-" + apeCacheVersion + "\"")
	}
}

func writeUnixPayloadDispatch(script *shellBuilder, payloads []payload, unix UnixLoaders, pattern string) {
	fmt.Fprintf(script, "case \"$k\" in\n%s)\n", pattern)
	for _, p := range payloads {
		writeMachineIf(script, p.Arch, "  ")
		writeUnixAssimilate(script, p)
		writeUnixExecViaLoader(script, p, unixLoaderForArch(unix, p.Arch))
		script.line("  fi")
	}
	writeShellUnsupported(script, "  ", "this ape program lacks $m support for $k")
	script.line("  ;;")
	script.line("esac")
}

func writeUnixAssimilate(script *shellBuilder, p payload) {
	script.line("    if [ x\"$1\" = x--assimilate ]; then")
	script.line("      exec 7<> \"$o\" || exit 121")
	writeAssimilationPrintfELFHeader(script, p)
	script.line("      exec 7<&-")
	script.line("      exit")
	script.line("    fi")
}

func writeUnixExecViaLoader(script *shellBuilder, p payload, loader []byte) {
	if len(loader) == 0 {
		writeShellUnsupported(script, "    ", "this ape program lacks a cached Unix loader for $m")
		return
	}
	fmt.Fprintf(script, "    t=\"${TMPDIR:-/tmp}/$l_%s\"\n", archName(p.Arch))
	script.line("    [ -x \"$t\" ] && exec \"$t\" \"$o\" \"$@\"")
	script.line("    mkdir -p \"${t%/*}\" || exit")
	fmt.Fprintf(script, "    dd if=\"$o\" bs=1 skip=LOADER_UNIX_%s_OFFSET count=$n_%s 2>/dev/null | gzip -dc >\"$t.$$\" || exit\n", strings.ToUpper(archName(p.Arch)), archName(p.Arch))
	script.line("    chmod 755 \"$t.$$\" || exit")
	script.line("    mv -f \"$t.$$\" \"$t\" || exit")
	script.line("    exec \"$t\" \"$o\" \"$@\"")
}

func writeDarwinDispatch(script *shellBuilder, payloads []payload, loaders DarwinLoaders) {
	script.line("case \"$k\" in")
	script.line("Darwin*)")
	for _, p := range payloads {
		writeMachineIf(script, p.Arch, "  ")
		switch p.Arch {
		case sys.AMD64:
			writeDarwinAMD64(script, loaders.AMD64)
		case sys.ARM64:
			writeDarwinARM64(script, loaders.ARM64)
		default:
			writeShellUnsupported(script, "    ", "unsupported Darwin machine $m")
		}
		script.line("  fi")
	}
	writeShellUnsupported(script, "  ", "this ape program lacks $m support for $k")
	script.line("  ;;")
	script.line("esac")
}

func writeDarwinAMD64(script *shellBuilder, loader []byte) {
	if len(loader) > 0 {
		writeDarwinLoader(script, "x86_64", loader, "LOADER_AMD64_OFFSET", true)
		return
	}
	writeShellUnsupported(script, "    ", "macOS x86_64 requires an amd64 payload or loader")
}

func writeDarwinARM64(script *shellBuilder, loader []byte) {
	if len(loader) > 0 {
		writeDarwinLoader(script, "arm64", loader, "LOADER_ARM64_OFFSET", true)
		return
	}
	writeShellUnsupported(script, "    ", "macOS arm64 requires an embedded ape-arm64 loader")
}

func writeDarwinLoader(script *shellBuilder, archName string, loader []byte, placeholder string, assimilate bool) {
	fmt.Fprintf(script, "    t=\"$t%s\"\n", loaderCacheSuffix(archName, loader))
	script.line("    mkdir -p \"${t%/*}\" || exit")
	if assimilate {
		script.line("    if [ x\"$1\" = x--assimilate ]; then")
		fmt.Fprintf(script, "      dd if=\"$o\" bs=1 skip=%s count=%d 2>/dev/null | gzip -dc >\"$t.$$\" || exit\n", placeholder, len(loader))
		script.line("      dd if=\"$t.$$\" of=\"$o\" bs=1 conv=notrunc 2>/dev/null || exit")
		script.line("      rm -f \"$t.$$\" || exit")
		script.line("      exit")
		script.line("    fi")
	}
	script.line("    [ -x \"$t\" ] && exec \"$t\" \"$o\" \"$@\"")
	fmt.Fprintf(script, "    dd if=\"$o\" bs=1 skip=%s count=%d 2>/dev/null | gzip -dc >\"$t.$$\" || exit\n", placeholder, len(loader))
	script.line("    chmod 755 \"$t.$$\" || exit")
	script.line("    mv -f \"$t.$$\" \"$t\" || exit")
	script.line("    exec \"$t\" \"$o\" \"$@\"")
}

func writeShellFailure(script *shellBuilder) {
	writeShellUnsupported(script, "", "this ape program lacks $m support for $k")
}

func writeShellUnsupported(script *shellBuilder, indent, message string) {
	fmt.Fprintf(script, "%secho \"$0: %s\" >&2\n", indent, message)
	fmt.Fprintf(script, "%sexit 127\n", indent)
}

func writeAssimilationPrintfELFHeader(script *shellBuilder, p payload) {
	fmt.Fprintf(script, "      printf \"$e_%s\" >&7\n", archName(p.Arch))
}

func writePrintfELFHeaderOctal(script io.Writer, p payload) {
	embeddedElf := makeEmbeddedElfHeader(p.ELF, p.Offset, p.MinLoad, pageSizeForArch(p.Arch), p.Arch)
	for _, b := range embeddedElf {
		fmt.Fprintf(script, "\\%03o", b)
	}
}

func shellSingleQuote(s string) string {
	return strings.ReplaceAll(s, `'`, `'"'"'`)
}

func writeMachineIf(script *shellBuilder, arch sys.ArchFamily, indent string) {
	script.WriteString(machineIf(arch, indent))
}

func hasDarwinLoader(loaders DarwinLoaders) bool {
	return len(loaders.AMD64) > 0 || len(loaders.ARM64) > 0
}

func loaderCacheName(prefix string, data []byte) string {
	if len(data) == 0 {
		return ".ape-go"
	}
	return ".ape-" + apeCacheVersion + loaderCacheSuffix(prefix, data)
}

func loaderCacheSuffix(prefix string, data []byte) string {
	if len(data) == 0 {
		return ""
	}
	sum := sha256.Sum256(data)
	return fmt.Sprintf("-%s-%x", prefix, sum[:8])
}

func pageSizeForArch(arch sys.ArchFamily) uint64 {
	if arch == sys.ARM64 {
		return pageSize16K
	}
	return pageSize4K
}

func apeHeredoc(payloads []payload, loaders DarwinLoaders, support SupportVector, debugMagic bool, customShell string) string {
	h := sha256.New()
	var buf [16]byte
	binary.LittleEndian.PutUint32(buf[:4], uint32(support))
	h.Write(buf[:4])
	if debugMagic {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	h.Write([]byte(customShell))
	for _, p := range payloads {
		binary.LittleEndian.PutUint16(buf[:2], archMachine(p.Arch))
		h.Write(buf[:2])
		binary.LittleEndian.PutUint64(buf[:8], p.Offset)
		h.Write(buf[:8])
		binary.LittleEndian.PutUint64(buf[:8], p.Size)
		h.Write(buf[:8])
		h.Write(p.Image)
	}
	h.Write(loaders.AMD64)
	h.Write(loaders.ARM64)
	sum := h.Sum(nil)
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	x := binary.LittleEndian.Uint64(sum[:8])
	name := []byte("justine000000")
	for i := len(name) - 1; i >= len("justine"); i-- {
		name[i] = digits[x%36]
		x /= 36
	}
	return string(name)
}

func validateHeredoc(heredoc, shellText string) error {
	if heredoc == "" || bytes.ContainsAny([]byte(heredoc), "'\n\r\t ") {
		return fmt.Errorf("invalid APE heredoc name %q", heredoc)
	}
	terminator := []byte("\n" + heredoc + "\n")
	if bytes.Contains([]byte("\n"+shellText+"\n"), terminator) {
		return fmt.Errorf("custom shell contains APE heredoc terminator %q", heredoc)
	}
	return nil
}

func writeAPEPrefix(header []byte, support SupportVector, heredoc string, debugMagic bool, peHeaderOffset uint32) int {
	if debugMagic {
		copy(header, []byte("APEDBG='\n\n"))
		if support&(SupportWindows|SupportXNU) != 0 {
			if peHeaderOffset == 0 {
				peHeaderOffset = dosPEHeaderOffset
			}
			finishGeneratingDosHeader(header, len("APEDBG='\n\n"), heredoc, peHeaderOffset)
			for i := dosELfanewOffset + 4; i < dosPEHeaderOffset; i++ {
				header[i] = ' '
			}
			return apeWindowsScriptOffset
		}
		copy(header[len("APEDBG='\n\n"):], []byte("'\n: <<'"+heredoc+"'\n"))
		return apeUnixScriptOffset
	}
	if support&SupportWindows != 0 {
		copy(header, []byte("MZqFpD='\n\n"))
		finishGeneratingDosHeader(header, len("MZqFpD='\n\n"), heredoc, peHeaderOffset)
		for i := dosELfanewOffset + 4; i < dosPEHeaderOffset; i++ {
			header[i] = ' '
		}
		return apeWindowsScriptOffset
	}
	copy(header[0:8], []byte("jartsr='"))
	header[8] = '\n'
	copy(header[9:], []byte("'\n: <<'"+heredoc+"'\n"))
	return apeUnixScriptOffset
}

func finishGeneratingDosHeader(header []byte, off int, heredoc string, peHeaderOffset uint32) {
	write16 := func(v uint16) {
		binary.LittleEndian.PutUint16(header[off:], v)
		off += 2
	}
	write16(0x1000) // MZ: lowers upper bound load / 16.
	write16(0xf800) // MZ: rolls greed on bss.
	write16(0)      // MZ: lower bound on stack segment.
	write16(0)      // MZ: initial stack pointer.
	write16(0)      // MZ: checksum.
	write16(0x0100) // MZ: initial instruction pointer.
	write16(0x0800) // MZ: increases code segment load lower bound.
	write16(0x0040) // MZ: relocation table offset.
	write16(0)      // MZ: overlay number.
	write16(0)      // MZ: overlay information.
	write16(0)
	write16(0)
	write16(0)
	write16(0)
	write16(0)

	terminator := []byte("' <<'" + heredoc + "'\n")
	terminatorOffset := dosELfanewOffset - len(terminator)
	copy(header[terminatorOffset:], terminator)
	binary.LittleEndian.PutUint32(header[dosELfanewOffset:], peHeaderOffset)
}

func makeEmbeddedElfHeader(origElf []byte, elfOffset, minLoad uint64, pageSize uint64, arch sys.ArchFamily) []byte {
	hdr := make([]byte, 64)
	copy(hdr[0:4], elfMagic)
	hdr[4] = elfClass64
	hdr[5] = elfDataLSB
	hdr[6] = 1
	hdr[7] = elfOSABIFreeBSD
	copy(hdr[16:18], origElf[16:18])
	switch arch {
	case sys.ARM64:
		binary.LittleEndian.PutUint16(hdr[18:], elfMachineARM64)
	default:
		binary.LittleEndian.PutUint16(hdr[18:], elfMachineAMD64)
	}
	binary.LittleEndian.PutUint32(hdr[20:], 1)
	copy(hdr[24:32], origElf[24:32])
	phoff := binary.LittleEndian.Uint64(origElf[32:40])
	binary.LittleEndian.PutUint64(hdr[32:], phoff-minLoad+elfOffset)
	binary.LittleEndian.PutUint64(hdr[40:], 0)
	binary.LittleEndian.PutUint32(hdr[48:], 0)
	binary.LittleEndian.PutUint16(hdr[52:], 64)
	copy(hdr[54:56], origElf[54:56])
	copy(hdr[56:58], origElf[56:58])
	binary.LittleEndian.PutUint16(hdr[58:], 64)
	binary.LittleEndian.PutUint16(hdr[60:], 0)
	binary.LittleEndian.PutUint16(hdr[62:], 0)
	return hdr
}

func cstring(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}
