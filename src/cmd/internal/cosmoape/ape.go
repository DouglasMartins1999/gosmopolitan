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
)

const (
	// HeaderSize is the fixed prologue reservation used by the current linker
	// integration. Future pass-based layout should make this dynamic.
	HeaderSize = 131072

	apeCacheVersion = "gosmo1"

	machoAMD64SkipPlaceholder = "MACHO_AMD64_SKIP"

	pageSize4K  = 4096
	pageSize16K = 16384

	// dosPEHeaderOffset is the current e_lfanew target for the synthetic PE
	// header. It intentionally mirrors the historical APE/DOS stub region.
	dosPEHeaderOffset      = 0x80
	dosELfanewOffset       = 0x3c
	apeWindowsScriptOffset = 0x400
	apeUnixScriptOffset    = 0x80
	apeMachoMinOffset      = 0x1000
	apeBlobAlignment       = 8

	elfMagic        = "\x7fELF"
	elfClass64      = 2
	elfDataLSB      = 1
	elfOSABIFreeBSD = 9
	elfMachineAMD64 = 0x3E
	elfMachineARM64 = 0xB7

	machoMagic64       = 0xFEEDFACF
	machoCPUTypeX64    = 0x01000007
	machoCPUSubtypeX64 = 0x80000003
	machoFileTypeExec  = 0x2
	machoFlagNoUndefs  = 0x1
	machoFlagSplitSegs = 0x200
	machoLCSegment64   = 0x19
	machoLCUUID        = 0x1b
	machoLCUnixThread  = 0x5
	machoThreadAMD64   = 0x4
	machoProtRead      = 0x1
	machoProtWrite     = 0x2
	machoProtExec      = 0x4

	elfSectionSymtab = 2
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

// SingleInput describes the current go-linker integration point: one ELF
// payload plus the Darwin loaders that make it executable on macOS.
type SingleInput struct {
	ELF     []byte
	Arch    sys.ArchFamily
	Loaders DarwinLoaders
}

// BuildSingle wraps one linker-produced ELF as an APE file.
func BuildSingle(in SingleInput) ([]byte, error) {
	return Build(BuildConfig{
		Inputs: []Input{{
			ELF:  in.ELF,
			Arch: in.Arch,
		}},
		Loaders: in.Loaders,
	})
}

// Input is one architecture-specific ELF payload to include in an APE file.
type Input struct {
	ELF  []byte
	Arch sys.ArchFamily
}

// BuildConfig configures APE generation.
type BuildConfig struct {
	Inputs      []Input
	Loaders     DarwinLoaders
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
	layout, err := planLayout(cfg.Inputs, HeaderSize)
	if err != nil {
		return nil, err
	}
	payloads := layout.Payloads

	switch strategy {
	case StrategyAPE:
	case StrategyPE, StrategyMacho:
		return nil, fmt.Errorf("%s strategy is not implemented yet", strategy)
	default:
		return nil, fmt.Errorf("unknown APE strategy %d", int(strategy))
	}

	header, err := makeAPEHeader(payloads, cfg.Loaders, cfg.Support, cfg.DebugMagic, cfg.CustomShell)
	if err != nil {
		return nil, err
	}

	out := make([]byte, int(layout.Size))
	copy(out, header)
	for _, p := range payloads {
		elfData := append([]byte(nil), p.ELF...)
		patchPayloadOffsets(elfData, p.Offset)
		copy(out[p.Offset:], elfData)
	}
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
	Size       uint64
}

func planLayout(inputs []Input, headerSize uint64) (layoutPlan, error) {
	if headerSize == 0 {
		return layoutPlan{}, fmt.Errorf("missing APE header size")
	}
	layout := layoutPlan{
		HeaderSize: headerSize,
		Payloads:   make([]payload, 0, len(inputs)),
		Size:       headerSize,
	}
	for _, input := range inputs {
		elfData := append([]byte(nil), input.ELF...)
		if err := validateELFInput(elfData, input.Arch); err != nil {
			return layoutPlan{}, err
		}
		if input.Arch == sys.AMD64 {
			elfData = EmitDynRela(elfData)
		}
		layout.Size = alignELFOffset(layout.Size, input.Arch)
		layout.Payloads = append(layout.Payloads, payload{
			ELF:    elfData,
			Arch:   input.Arch,
			Offset: layout.Size,
			Size:   uint64(len(elfData)),
		})
		layout.Size += uint64(len(elfData))
	}
	if err := validatePayloads(layout.Payloads); err != nil {
		return layoutPlan{}, err
	}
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

type payload struct {
	ELF    []byte
	Arch   sys.ArchFamily
	Offset uint64
	Size   uint64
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

func patchPayloadOffsets(elfData []byte, payloadOffset uint64) {
	elfPhoff := binary.LittleEndian.Uint64(elfData[32:40])
	elfPhnum := binary.LittleEndian.Uint16(elfData[56:58])
	phentsize := int(binary.LittleEndian.Uint16(elfData[54:56]))
	for i := 0; i < int(elfPhnum); i++ {
		phoff := int(elfPhoff) + i*phentsize
		pType := binary.LittleEndian.Uint32(elfData[phoff : phoff+4])
		if pType != 1 && pType != 2 { // PT_LOAD or PT_DYNAMIC
			continue
		}
		offField := phoff + 8
		old := binary.LittleEndian.Uint64(elfData[offField : offField+8])
		binary.LittleEndian.PutUint64(elfData[offField:offField+8], old+payloadOffset)
	}
}

func align(x uint64, a uint64) uint64 {
	return (x + a - 1) &^ (a - 1)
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

func makeAPEHeader(payloads []payload, loaders DarwinLoaders, support SupportVector, debugMagic bool, customShell string) ([]byte, error) {
	if err := validatePayloads(payloads); err != nil {
		return nil, err
	}
	header := make([]byte, HeaderSize)
	heredoc := apeHeredoc(payloads, loaders, support, debugMagic, customShell)
	if err := validateHeredoc(heredoc, customShell); err != nil {
		return nil, err
	}

	var machoHeader []byte
	var machoOffset, machoSize int
	if amd64Payload, ok := payloadForArch(payloads, sys.AMD64); ok {
		elfEntry := binary.LittleEndian.Uint64(amd64Payload.ELF[24:32])
		machoHeader = makeMachoHeader(amd64Payload.ELF, amd64Payload.Offset, elfEntry)
		machoSize = len(machoHeader)
	}

	scriptOffset := writeAPEPrefix(header, support, heredoc, debugMagic)
	scriptBytes := makeAPEShellScript(payloads, loaders, support, heredoc, customShell, machoOffset, machoSize)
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
	if machoSize > 0 {
		machoOffset = alignInt(scriptEnd, apeBlobAlignment)
		if machoOffset < apeMachoMinOffset {
			machoOffset = apeMachoMinOffset
		}
		if machoOffset+machoSize > HeaderSize {
			return nil, fmt.Errorf("APE Mach-O header too large to fit in header")
		}
	}

	loaderBlobs := []loaderBlob{
		{placeholder: "LOADER_AMD64_OFFSET", data: loaders.AMD64},
		{placeholder: "LOADER_ARM64_OFFSET", data: loaders.ARM64},
	}
	nextLoaderOffset := scriptEnd
	if machoSize > 0 && nextLoaderOffset < machoOffset+machoSize {
		nextLoaderOffset = machoOffset + machoSize
	}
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
	if machoSize > 0 {
		patchDecimalPlaceholder(header[scriptOffset:scriptEnd], machoAMD64SkipPlaceholder, machoOffset/8)
	}

	if support&SupportWindows != 0 {
		writePEHeader(header, payloads[0].Arch)
	}
	if machoSize > 0 && machoOffset+machoSize <= HeaderSize {
		copy(header[machoOffset:], machoHeader)
	}
	if scriptOffset > 0 {
		header[scriptOffset-1] = '\n'
	}
	padAPEHeader(header, scriptEnd, HeaderSize, reservedHeaderRanges(machoOffset, machoSize, loaderBlobs))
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

func reservedHeaderRanges(machoOffset, machoSize int, loaders []loaderBlob) []reservedRange {
	var ranges []reservedRange
	if machoSize > 0 {
		ranges = append(ranges, reservedRange{start: machoOffset, end: machoOffset + machoSize})
	}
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

func makeAPEShellScript(payloads []payload, loaders DarwinLoaders, support SupportVector, heredoc, customShell string, machoOffset, machoSize int) []byte {
	var script shellBuilder
	writeShellMarker(&script, heredoc)
	writeCustomShell(&script, customShell)
	writePrintfELFHeaderVariables(&script, payloads)
	writeShellPreamble(&script, loaders)
	if support&SupportUnix != 0 {
		writeUnixPayloadDispatch(&script, payloads, "Linux*")
	}
	if support&SupportXNU != 0 {
		writeDarwinDispatch(&script, payloads, loaders, machoOffset, machoSize)
	}
	if support&SupportUnix != 0 {
		writeUnixPayloadDispatch(&script, payloads, "FreeBSD*|OpenBSD*|NetBSD*")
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

func writePrintfELFHeaderVariables(script *shellBuilder, payloads []payload) {
	for _, p := range payloads {
		fmt.Fprintf(script, "e_%s='", archName(p.Arch))
		writePrintfELFHeaderOctal(script, p)
		script.WriteString("'\n")
		script.WriteString("printf '")
		writePrintfELFHeaderOctal(script, p)
		script.WriteString("' >/dev/null 2>&1\n")
	}
}

func writeShellPreamble(script *shellBuilder, loaders DarwinLoaders) {
	script.line("o=${0:-$PWD/a.out}")
	script.line("case \"$o\" in */*) ;; *) q=$(command -v \"$o\" 2>/dev/null) && o=$q ;; esac")
	script.line("case \"$o\" in /*) ;; *) d=${o%/*}; b=${o##*/}; [ \"$d\" = \"$o\" ] && d=.; q=$(cd \"$d\" 2>/dev/null && pwd -P) && o=$q/$b ;; esac")
	if hasDarwinLoader(loaders) {
		script.line("[ x\"$1\" != x--assimilate ] && type ape >/dev/null 2>&1 && exec ape \"$o\" \"$@\"")
	}
	script.line("m=$(uname -m 2>/dev/null) || m=x86_64")
	script.line("k=$(uname -s 2>/dev/null) || k=unknown")
	if hasDarwinLoader(loaders) {
		script.line("t=\"${TMPDIR:-${HOME:-.}}/.ape-" + apeCacheVersion + "\"")
	}
}

func writeUnixPayloadDispatch(script *shellBuilder, payloads []payload, pattern string) {
	fmt.Fprintf(script, "case \"$k\" in\n%s)\n", pattern)
	script.line("  t=\"${TMPDIR:-/tmp}/.ape.$$.$(id -u 2>/dev/null || echo 0)\"")
	script.line("  trap 'rm -f \"$t\"' EXIT")
	for _, p := range payloads {
		writeMachineIf(script, p.Arch, "  ")
		writeUnixAssimilate(script, p)
		writeUnixExtract(script, p)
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

func writeUnixExtract(script *shellBuilder, p payload) {
	fmt.Fprintf(script, "    dd if=\"$o\" of=\"$t\" bs=1 skip=%d count=%d 2>/dev/null || exit\n", p.Offset, p.Size)
	script.line("    chmod +x \"$t\" || exit")
	script.line("    exec \"$t\" \"$@\"")
}

func writeDarwinDispatch(script *shellBuilder, payloads []payload, loaders DarwinLoaders, machoOffset, machoSize int) {
	script.line("case \"$k\" in")
	script.line("Darwin*)")
	for _, p := range payloads {
		writeMachineIf(script, p.Arch, "  ")
		switch p.Arch {
		case sys.AMD64:
			writeDarwinAMD64(script, loaders.AMD64, machoOffset, machoSize)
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

func writeDarwinAMD64(script *shellBuilder, loader []byte, machoOffset, machoSize int) {
	if len(loader) > 0 {
		writeDarwinLoader(script, "x86_64", loader, "LOADER_AMD64_OFFSET", true)
		return
	}
	if machoSize > 0 {
		bs := 8
		count := (machoSize + bs - 1) / bs
		fmt.Fprintf(script, "    dd if=\"$o\" of=\"$o\" bs=%d skip=%s count=%d conv=notrunc 2>/dev/null || exit\n", bs, machoAMD64SkipPlaceholder, count)
		script.line("    exec \"$o\" \"$@\"")
		return
	}
	writeShellUnsupported(script, "    ", "macOS x86_64 requires an amd64 payload or loader")
}

func writeDarwinARM64(script *shellBuilder, loader []byte) {
	if len(loader) > 0 {
		writeDarwinLoader(script, "arm64", loader, "LOADER_ARM64_OFFSET", true)
		return
	}
	writeShellUnsupported(script, "    ", "macOS arm64 requires an embedded ape-m1 loader")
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
	embeddedElf := makeEmbeddedElfHeader(p.ELF, p.Offset, pageSizeForArch(p.Arch), p.Arch)
	for _, b := range embeddedElf {
		fmt.Fprintf(script, "\\%03o", b)
	}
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
		h.Write(p.ELF)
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

func writeAPEPrefix(header []byte, support SupportVector, heredoc string, debugMagic bool) int {
	if debugMagic {
		copy(header, []byte("APEDBG='\n\n"))
		if support&(SupportWindows|SupportXNU) != 0 {
			finishGeneratingDosHeader(header, len("APEDBG='\n\n"), heredoc, dosPEHeaderOffset)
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
		finishGeneratingDosHeader(header, len("MZqFpD='\n\n"), heredoc, dosPEHeaderOffset)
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

func makeEmbeddedElfHeader(origElf []byte, elfOffset uint64, pageSize uint64, arch sys.ArchFamily) []byte {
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
	binary.LittleEndian.PutUint64(hdr[32:], phoff+elfOffset)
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

func makeMachoHeader(elfData []byte, elfOffset uint64, entry uint64) []byte {
	var buf bytes.Buffer
	loads := machoLoadSegments(elfData, elfOffset)
	if len(loads) == 0 {
		elfSize := uint64(len(elfData))
		loads = append(loads, machoLoadSegment{name: "__APE0", vmaddr: 0x400000, vmsize: elfSize, fileoff: elfOffset, filesize: elfSize, initprot: machoProtRead | machoProtExec})
	}
	if symEntry, ok := findELFSymbol(elfData, "_apple"); ok {
		entry = symEntry
	} else if symEntry, ok := findELFSymbol(elfData, "_start"); ok {
		entry = symEntry
	}
	uuid := machoUUID(elfData, elfOffset)
	binary.Write(&buf, binary.LittleEndian, uint32(machoMagic64))
	binary.Write(&buf, binary.LittleEndian, uint32(machoCPUTypeX64))
	binary.Write(&buf, binary.LittleEndian, uint32(machoCPUSubtypeX64))
	binary.Write(&buf, binary.LittleEndian, uint32(machoFileTypeExec))
	binary.Write(&buf, binary.LittleEndian, uint32(len(loads)+3))
	binary.Write(&buf, binary.LittleEndian, uint32((len(loads)+1)*72+24+184))
	binary.Write(&buf, binary.LittleEndian, uint32(machoFlagNoUndefs))
	binary.Write(&buf, binary.LittleEndian, uint32(0))
	writeSegment64(&buf, "__PAGEZERO", 0, 0x200000, 0, 0, 0, 0)
	for _, seg := range loads {
		vmsize := seg.vmsize
		if vmsize < seg.filesize {
			vmsize = seg.filesize
		}
		writeSegment64(&buf, seg.name, seg.vmaddr, vmsize, seg.fileoff, seg.filesize, machoProtRead|machoProtWrite|machoProtExec, seg.initprot)
	}
	binary.Write(&buf, binary.LittleEndian, uint32(machoLCUUID))
	binary.Write(&buf, binary.LittleEndian, uint32(24))
	buf.Write(uuid[:])
	binary.Write(&buf, binary.LittleEndian, uint32(machoLCUnixThread))
	binary.Write(&buf, binary.LittleEndian, uint32(184))
	binary.Write(&buf, binary.LittleEndian, uint32(machoThreadAMD64))
	binary.Write(&buf, binary.LittleEndian, uint32(42))
	for i := 0; i < 16; i++ {
		binary.Write(&buf, binary.LittleEndian, uint64(0))
	}
	binary.Write(&buf, binary.LittleEndian, entry)
	binary.Write(&buf, binary.LittleEndian, uint64(0))
	for i := 0; i < 4; i++ {
		binary.Write(&buf, binary.LittleEndian, uint64(0))
	}
	return buf.Bytes()
}

type machoLoadSegment struct {
	name     string
	vmaddr   uint64
	vmsize   uint64
	fileoff  uint64
	filesize uint64
	initprot uint32
}

func machoLoadSegments(elfData []byte, elfOffset uint64) []machoLoadSegment {
	if len(elfData) < 64 {
		return nil
	}
	elfPhoff := binary.LittleEndian.Uint64(elfData[32:40])
	elfPhnum := binary.LittleEndian.Uint16(elfData[56:58])
	phentsize := int(binary.LittleEndian.Uint16(elfData[54:56]))
	var loads []machoLoadSegment
	for i := 0; i < int(elfPhnum); i++ {
		phoff := int(elfPhoff) + i*phentsize
		if phoff+56 > len(elfData) {
			break
		}
		if binary.LittleEndian.Uint32(elfData[phoff:phoff+4]) != 1 {
			continue
		}
		pFlags := binary.LittleEndian.Uint32(elfData[phoff+4 : phoff+8])
		pOffset := binary.LittleEndian.Uint64(elfData[phoff+8 : phoff+16])
		pVaddr := binary.LittleEndian.Uint64(elfData[phoff+16 : phoff+24])
		pFilesz := binary.LittleEndian.Uint64(elfData[phoff+32 : phoff+40])
		pMemsz := binary.LittleEndian.Uint64(elfData[phoff+40 : phoff+48])
		initprot := phdrFlagsToMachoProt(pFlags)
		if initprot&machoProtExec != 0 {
			initprot |= machoProtRead
		}
		loads = append(loads, machoLoadSegment{
			name:     fmt.Sprintf("__APE%d", len(loads)),
			vmaddr:   pVaddr,
			vmsize:   pMemsz,
			fileoff:  pOffset + elfOffset,
			filesize: pFilesz,
			initprot: initprot,
		})
	}
	return loads
}

func phdrFlagsToMachoProt(flags uint32) uint32 {
	var prot uint32
	if flags&4 != 0 {
		prot |= machoProtRead
	}
	if flags&2 != 0 {
		prot |= machoProtWrite
	}
	if flags&1 != 0 {
		prot |= machoProtExec
	}
	return prot
}

func machoUUID(elfData []byte, elfOffset uint64) [16]byte {
	h := sha256.New()
	var off [8]byte
	binary.LittleEndian.PutUint64(off[:], elfOffset)
	h.Write(off[:])
	h.Write(elfData)
	sum := h.Sum(nil)
	var uuid [16]byte
	copy(uuid[:], sum[:16])
	return uuid
}

func findELFSymbol(elfData []byte, name string) (uint64, bool) {
	if len(elfData) < 64 {
		return 0, false
	}
	shoff := binary.LittleEndian.Uint64(elfData[40:48])
	shentsize := int(binary.LittleEndian.Uint16(elfData[58:60]))
	shnum := int(binary.LittleEndian.Uint16(elfData[60:62]))
	if shoff == 0 || shentsize == 0 || shnum == 0 {
		return 0, false
	}
	for i := 0; i < shnum; i++ {
		off := int(shoff) + i*shentsize
		if off+64 > len(elfData) {
			return 0, false
		}
		if binary.LittleEndian.Uint32(elfData[off+4:off+8]) != elfSectionSymtab {
			continue
		}
		link := int(binary.LittleEndian.Uint32(elfData[off+40 : off+44]))
		if link < 0 || link >= shnum {
			continue
		}
		strtabOff := int(shoff) + link*shentsize
		if strtabOff+64 > len(elfData) {
			continue
		}
		symOff := binary.LittleEndian.Uint64(elfData[off+24 : off+32])
		symSize := binary.LittleEndian.Uint64(elfData[off+32 : off+40])
		symEnt := binary.LittleEndian.Uint64(elfData[off+56 : off+64])
		strOff := binary.LittleEndian.Uint64(elfData[strtabOff+24 : strtabOff+32])
		strSize := binary.LittleEndian.Uint64(elfData[strtabOff+32 : strtabOff+40])
		if symEnt == 0 || symOff+symSize > uint64(len(elfData)) || strOff+strSize > uint64(len(elfData)) {
			continue
		}
		for pos := symOff; pos+24 <= symOff+symSize; pos += symEnt {
			stName := binary.LittleEndian.Uint32(elfData[pos : pos+4])
			if uint64(stName) >= strSize {
				continue
			}
			symName := cstring(elfData[strOff+uint64(stName) : strOff+strSize])
			if symName == name {
				return binary.LittleEndian.Uint64(elfData[pos+8 : pos+16]), true
			}
		}
	}
	return 0, false
}

func cstring(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

func writeSegment64(buf *bytes.Buffer, name string, vmaddr, vmsize, fileoff, filesize uint64, maxprot, initprot uint32) {
	binary.Write(buf, binary.LittleEndian, uint32(machoLCSegment64))
	binary.Write(buf, binary.LittleEndian, uint32(72))
	var segname [16]byte
	copy(segname[:], name)
	buf.Write(segname[:])
	binary.Write(buf, binary.LittleEndian, vmaddr)
	binary.Write(buf, binary.LittleEndian, vmsize)
	binary.Write(buf, binary.LittleEndian, fileoff)
	binary.Write(buf, binary.LittleEndian, filesize)
	binary.Write(buf, binary.LittleEndian, maxprot)
	binary.Write(buf, binary.LittleEndian, initprot)
	binary.Write(buf, binary.LittleEndian, uint32(0))
	binary.Write(buf, binary.LittleEndian, uint32(0))
}

func writePEHeader(header []byte, arch sys.ArchFamily) {
	peStart := 0x80
	copy(header[peStart:], []byte{'P', 'E', 0, 0})
	coffStart := peStart + 4
	machineType := uint16(0x8664)
	if arch == sys.ARM64 {
		machineType = 0xAA64
	}
	binary.LittleEndian.PutUint16(header[coffStart+0:], machineType)
	binary.LittleEndian.PutUint16(header[coffStart+2:], 1)
	binary.LittleEndian.PutUint16(header[coffStart+16:], 240)
	binary.LittleEndian.PutUint16(header[coffStart+18:], 0x22)
	optStart := coffStart + 20
	binary.LittleEndian.PutUint16(header[optStart+0:], 0x20B)
	header[optStart+2] = 1
	binary.LittleEndian.PutUint32(header[optStart+4:], 0x200)
	binary.LittleEndian.PutUint32(header[optStart+16:], 0x1000)
	binary.LittleEndian.PutUint32(header[optStart+20:], 0x1000)
	binary.LittleEndian.PutUint64(header[optStart+24:], 0x140000000)
	binary.LittleEndian.PutUint32(header[optStart+32:], 0x1000)
	binary.LittleEndian.PutUint32(header[optStart+36:], 0x200)
	binary.LittleEndian.PutUint16(header[optStart+40:], 6)
	binary.LittleEndian.PutUint16(header[optStart+48:], 6)
	binary.LittleEndian.PutUint32(header[optStart+56:], 0x2000)
	binary.LittleEndian.PutUint32(header[optStart+60:], 0x200)
	binary.LittleEndian.PutUint16(header[optStart+68:], 3)
	binary.LittleEndian.PutUint16(header[optStart+70:], 0x8160)
	binary.LittleEndian.PutUint64(header[optStart+72:], 0x100000)
	binary.LittleEndian.PutUint64(header[optStart+80:], 0x1000)
	binary.LittleEndian.PutUint64(header[optStart+88:], 0x100000)
	binary.LittleEndian.PutUint64(header[optStart+96:], 0x1000)
	binary.LittleEndian.PutUint32(header[optStart+108:], 16)
	sectStart := optStart + 240
	copy(header[sectStart:], []byte(".text\x00\x00\x00"))
	binary.LittleEndian.PutUint32(header[sectStart+8:], 0x1000)
	binary.LittleEndian.PutUint32(header[sectStart+12:], 0x1000)
	binary.LittleEndian.PutUint32(header[sectStart+16:], 0x200)
	binary.LittleEndian.PutUint32(header[sectStart+20:], 0x200)
	binary.LittleEndian.PutUint32(header[sectStart+36:], 0x60000020)
}
