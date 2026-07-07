// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cosmoape

import (
	"archive/zip"
	"bytes"
	"cmd/internal/sys"
	"encoding/binary"
	"io"
	"testing"
)

func TestBuildSingleAPEHeaderInvariants(t *testing.T) {
	elf := minimalELF(t, elfMachineAMD64)
	ape, err := BuildSingle(SingleInput{
		ELF:  elf,
		Arch: sys.AMD64,
		Loaders: DarwinLoaders{
			AMD64: []byte("amd64-loader-gz"),
			ARM64: []byte("arm64-loader-gz"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasAPEMagic(ape) {
		t.Fatalf("bad APE magic: %q", ape[:8])
	}
	if off := bytes.Index(ape[:8192], []byte("printf '")); off < 0 {
		t.Fatalf("missing printf ELF header in first 8192 bytes")
	}
	for _, want := range [][]byte{
		[]byte(".ape-gosmo1"),
		[]byte("-x86_64-"),
		[]byte("Darwin*)"),
		[]byte("#'\"\n"),
	} {
		if !bytes.Contains(ape[:HeaderSize], want) {
			t.Fatalf("header missing %q", want)
		}
	}
	if bytes.Contains(ape[:HeaderSize], []byte("LOADER_AMD64_OFFSET")) ||
		bytes.Contains(ape[:HeaderSize], []byte("LOADER_ARM64_OFFSET")) {
		t.Fatalf("loader offset placeholder was not patched")
	}
	if got := string(ape[HeaderSize : HeaderSize+4]); got != elfMagic {
		t.Fatalf("ELF payload not written at header boundary: %q", got)
	}
}

func TestBuildFatAPEHasMultipleELFHeadersAndPayloads(t *testing.T) {
	amd64ELF := minimalELF(t, elfMachineAMD64)
	arm64ELF := minimalELF(t, elfMachineARM64)
	ape, err := Build(BuildConfig{
		Inputs: []Input{
			{ELF: amd64ELF, Arch: sys.AMD64},
			{ELF: arm64ELF, Arch: sys.ARM64},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := bytes.Count(ape[:8192], []byte("printf '")); got < 2 {
		t.Fatalf("printf ELF headers = %d, want at least 2", got)
	}
	if !bytes.Contains(ape[:8192], []byte("\\076\\000")) {
		t.Fatalf("missing amd64 e_machine encoding")
	}
	if !bytes.Contains(ape[:8192], []byte("\\267\\000")) {
		t.Fatalf("missing arm64 e_machine encoding")
	}
	if got := bytes.Count(ape, []byte(elfMagic)); got < 2 {
		t.Fatalf("ELF payload magic count = %d, want at least 2", got)
	}
}

func TestInputsFromAPEExtractsFatPayloads(t *testing.T) {
	amd64ELF := minimalELF(t, elfMachineAMD64)
	arm64ELF := minimalELF(t, elfMachineARM64)
	ape, err := Build(BuildConfig{
		Inputs: []Input{
			{ELF: amd64ELF, Arch: sys.AMD64},
			{ELF: arm64ELF, Arch: sys.ARM64},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	inputs, err := InputsFromAPE(ape)
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) != 2 {
		t.Fatalf("inputs = %d, want 2", len(inputs))
	}
	if inputs[0].Arch != sys.AMD64 || inputs[1].Arch != sys.ARM64 {
		t.Fatalf("input arches = %v, %v; want amd64, arm64", inputs[0].Arch, inputs[1].Arch)
	}
	if !bytes.HasPrefix(inputs[0].ELF, []byte(elfMagic)) || !bytes.HasPrefix(inputs[1].ELF, []byte(elfMagic)) {
		t.Fatalf("extracted payloads are not ELF images")
	}
}

func TestInputFromImageAcceptsRawELFAndSingleAPE(t *testing.T) {
	elf := minimalELF(t, elfMachineAMD64)
	raw, err := InputFromImage(elf)
	if err != nil {
		t.Fatal(err)
	}
	if raw.Arch != sys.AMD64 || !bytes.Equal(raw.ELF, elf) {
		t.Fatalf("raw input = {%v %d bytes}, want amd64 original ELF", raw.Arch, len(raw.ELF))
	}
	ape, err := Build(BuildConfig{Inputs: []Input{{ELF: elf, Arch: sys.AMD64}}})
	if err != nil {
		t.Fatal(err)
	}
	fromAPE, err := InputFromImage(ape)
	if err != nil {
		t.Fatal(err)
	}
	if fromAPE.Arch != sys.AMD64 || !bytes.HasPrefix(fromAPE.ELF, []byte(elfMagic)) {
		t.Fatalf("single APE input = {%v %d bytes}, want amd64 ELF", fromAPE.Arch, len(fromAPE.ELF))
	}
}

func TestInputFromImagePreservesWindowsPEForCombine(t *testing.T) {
	amd64APE, err := Build(BuildConfig{
		Inputs: []Input{{ELF: minimalELFWithPE(t), Arch: sys.AMD64}},
	})
	if err != nil {
		t.Fatal(err)
	}
	amd64Input, err := InputFromImage(amd64APE)
	if err != nil {
		t.Fatal(err)
	}
	if len(amd64Input.PEHeader) == 0 || amd64Input.PELfanew == 0 {
		t.Fatalf("extracted amd64 APE input lost PE header metadata")
	}
	fat, err := Build(BuildConfig{
		Inputs: []Input{
			amd64Input,
			{ELF: minimalELF(t, elfMachineARM64), Arch: sys.ARM64},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(fat, []byte("MZqFpD='\n\n")) {
		t.Fatalf("combined APE does not advertise Windows: %q", fat[:8])
	}
	eLfanew := binary.LittleEndian.Uint32(fat[dosELfanewOffset:])
	if eLfanew == 0 || int(eLfanew)+4 > len(fat) {
		t.Fatalf("combined APE e_lfanew = %#x", eLfanew)
	}
	if got := string(fat[eLfanew : eLfanew+4]); got != "PE\x00\x00" {
		t.Fatalf("combined APE PE header = %q", got)
	}
}

func TestInputFromImageRejectsFatAPE(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{
			{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64},
			{ELF: minimalELF(t, elfMachineARM64), Arch: sys.ARM64},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = InputFromImage(ape)
	if err == nil {
		t.Fatalf("InputFromImage unexpectedly accepted a fat APE")
	}
	if !bytes.Contains([]byte(err.Error()), []byte("contains 2 ELF payloads")) {
		t.Fatalf("error = %v, want fat APE rejection", err)
	}
}

func TestNormalizeExtractedELFClearsUnavailableSectionMetadata(t *testing.T) {
	elf := minimalELF(t, elfMachineAMD64)
	binary.LittleEndian.PutUint64(elf[40:], uint64(len(elf)+4096)) // e_shoff
	binary.LittleEndian.PutUint16(elf[58:], 64)                    // e_shentsize
	binary.LittleEndian.PutUint16(elf[60:], 2)                     // e_shnum
	binary.LittleEndian.PutUint16(elf[62:], 1)                     // e_shstrndx

	normalizeExtractedELFOffsets(elf, 0)
	if got := binary.LittleEndian.Uint64(elf[40:]); got != 0 {
		t.Fatalf("e_shoff = %#x, want cleared section table", got)
	}
	if _, err := Build(BuildConfig{Inputs: []Input{{ELF: elf, Arch: sys.AMD64}}}); err != nil {
		t.Fatalf("Build rejected normalized payload: %v", err)
	}
}

func TestEmitDynRelaIsIdempotent(t *testing.T) {
	elf := minimalELF(t, elfMachineAMD64)
	binary.LittleEndian.PutUint32(elf[64+4:], 4) // PF_R, scanned by EmitDynRela.
	binary.LittleEndian.PutUint64(elf[256:], 0x400000)

	once := EmitDynRela(elf)
	twice := EmitDynRela(once)
	if got, want := binary.LittleEndian.Uint16(twice[56:58]), binary.LittleEndian.Uint16(once[56:58]); got != want {
		t.Fatalf("program headers after second EmitDynRela = %d, want %d", got, want)
	}
	if len(twice) != len(once) {
		t.Fatalf("size after second EmitDynRela = %d, want %d", len(twice), len(once))
	}
}

func TestShellScriptMarkerIsAssimilateCompatible(t *testing.T) {
	ape, err := BuildSingle(SingleInput{
		ELF:  minimalELF(t, elfMachineAMD64),
		Arch: sys.AMD64,
	})
	if err != nil {
		t.Fatal(err)
	}
	off, ok := FindShellScriptOffset(ape)
	if !ok {
		t.Fatalf("missing assimilate-compatible shell script marker")
	}
	if off >= 4096 {
		t.Fatalf("shell script marker offset = %d, want first 4096 bytes", off)
	}
	marker := bytes.Index(ape[:4096], []byte("#'\"\n\n"))
	if marker < 0 {
		t.Fatalf("shell script marker is not followed by blank line")
	}
	if bytes.Index(ape[off:8192], []byte("printf '")) < 0 {
		t.Fatalf("shell script does not contain a printf ELF header after marker")
	}
}

func TestAPEHeredocIsDeterministicAndContentNamed(t *testing.T) {
	cfg := BuildConfig{
		Inputs: []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Loaders: DarwinLoaders{
			AMD64: []byte("amd64-loader-gz"),
			ARM64: []byte("arm64-loader-gz"),
		},
	}
	a, err := Build(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Build(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a[:HeaderSize], b[:HeaderSize]) {
		t.Fatalf("APE header is not deterministic")
	}
	start := bytes.Index(a[:0x80], []byte("justine"))
	if start < 0 {
		t.Fatalf("missing deterministic justine heredoc in DOS prefix")
	}
	name := a[start : start+13]
	if bytes.Count(a[:HeaderSize], name) < 2 {
		t.Fatalf("heredoc name %q not repeated in prefix and body", name)
	}

	cfg.Loaders.AMD64 = []byte("different-loader-gz")
	c, err := Build(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(c[:0x80], name) {
		t.Fatalf("heredoc name did not change after content changed")
	}
}

func TestAPEHeredocRejectsAccidentalTerminator(t *testing.T) {
	if err := validateHeredoc("justineabc123", "echo before\njustineabc123\necho after"); err == nil {
		t.Fatalf("validateHeredoc accepted accidental terminator")
	}
}

func TestAPEWindowsDosHeaderMatchesCosmopolitanShape(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(ape, []byte("jartsr='")) {
		t.Fatalf("APE without ape_pe should not advertise Windows: %q", ape[:8])
	}
	if bytes.Contains(ape[:HeaderSize], []byte("PE\x00\x00")) {
		t.Fatalf("APE without ape_pe contains synthetic PE signature")
	}
}

func TestAPEWindowsDosHeaderUsesRealApePE(t *testing.T) {
	elf := minimalELFWithPE(t)
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: elf, Arch: sys.AMD64}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(ape, []byte("MZqFpD='\n\n")) {
		t.Fatalf("bad DOS magic prefix: %q", ape[:10])
	}
	want16 := []uint16{
		0x1000,
		0xf800,
		0,
		0,
		0,
		0x0100,
		0x0800,
		0x0040,
		0,
		0,
		0,
		0,
		0,
		0,
		0,
	}
	for i, want := range want16 {
		off := len("MZqFpD='\n\n") + i*2
		if got := binary.LittleEndian.Uint16(ape[off:]); got != want {
			t.Fatalf("DOS word at %#x = %#x, want %#x", off, got, want)
		}
	}
	wantPE := expectedTestPELfanew(t)
	if got := binary.LittleEndian.Uint32(ape[dosELfanewOffset:]); got != wantPE {
		t.Fatalf("e_lfanew = %#x, want real ape_pe at %#x", got, wantPE)
	}
	if got := string(ape[wantPE : wantPE+4]); got != "PE\x00\x00" {
		t.Fatalf("PE header at e_lfanew = %q", got)
	}
	opt := int(wantPE) + 24
	if got := binary.LittleEndian.Uint32(ape[opt+16:]); got != HeaderSize+0x1000 {
		t.Fatalf("AddressOfEntryPoint = %#x, want skewed", got)
	}
	if got := binary.LittleEndian.Uint32(ape[opt+56:]); got != HeaderSize+0x2000 {
		t.Fatalf("SizeOfImage = %#x, want skewed", got)
	}
	if got := binary.LittleEndian.Uint32(ape[opt+60:]); got != HeaderSize+0x1000 {
		t.Fatalf("SizeOfHeaders = %#x, want skewed", got)
	}
	sect := opt + 240
	if got := binary.LittleEndian.Uint32(ape[sect+12:]); got != HeaderSize+0x1000 {
		t.Fatalf("section VirtualAddress = %#x, want skewed", got)
	}
	if got := binary.LittleEndian.Uint32(ape[sect+20:]); got != HeaderSize+0x1000 {
		t.Fatalf("section PointerToRawData = %#x, want skewed", got)
	}
	if !bytes.Contains(ape[:dosELfanewOffset], []byte("' <<'justine")) {
		t.Fatalf("DOS prefix missing deterministic heredoc terminator: %q", ape[:dosELfanewOffset])
	}
	if off, ok := FindShellScriptOffset(ape); !ok || off < apeWindowsScriptOffset {
		t.Fatalf("script offset = %d, %v, want at or after %d", off, ok, apeWindowsScriptOffset)
	}
}

func TestWindowsMZKeepsExpectedEarlyNULs(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: minimalELFWithPE(t), Arch: sys.AMD64}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(ape[:dosPEHeaderOffset+4], []byte{0}) {
		t.Fatalf("MZ/PE prologue unexpectedly lacks early NUL bytes")
	}
	if got := binary.LittleEndian.Uint32(ape[dosELfanewOffset:]); got != expectedTestPELfanew(t) {
		t.Fatalf("e_lfanew = %#x, want %#x", got, expectedTestPELfanew(t))
	}
}

func TestUnixOnlyJartsrOmitsPEHeader(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs:  []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Support: SupportUnix | SupportXNU,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(ape, []byte("jartsr='")) {
		t.Fatalf("bad Unix-only magic: %q", ape[:8])
	}
	if bytes.Contains(ape[:4096], []byte("PE\x00\x00")) {
		t.Fatalf("Unix-only jartsr prologue contains PE header")
	}
}

func TestAPEShellPreambleFollowsCosmopolitanOrdering(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Loaders: DarwinLoaders{
			AMD64: []byte("amd64-loader-gz"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	script := apeShellScript(t, ape)
	wantOrder := [][]byte{
		[]byte("printf '"),
		[]byte("o=${0:-$PWD/a.out}"),
		[]byte("m=$(uname -m 2>/dev/null) || m=x86_64"),
		[]byte("k=$(uname -s 2>/dev/null) || k=unknown"),
		[]byte("[ x\"$1\" != x--assimilate ] && [ x\"$k\" != xDarwin ] && type ape >/dev/null 2>&1 && exec ape \"$o\" \"$@\""),
		[]byte("case \"$k\" in\nLinux*)"),
		[]byte("case \"$k\" in\nDarwin*)"),
		[]byte("case \"$k\" in\nFreeBSD*|OpenBSD*|NetBSD*)"),
	}
	last := -1
	for _, want := range wantOrder {
		off := bytes.Index(script, want)
		if off < 0 {
			t.Fatalf("script missing %q", want)
		}
		if off <= last {
			t.Fatalf("script order for %q = %d, want after %d", want, off, last)
		}
		last = off
	}
}

func TestAPEShellSupportVectorControlsDispatch(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs:  []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Support: SupportXNU | SupportWindows,
		Loaders: DarwinLoaders{
			AMD64: []byte("amd64-loader-gz"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	script := apeShellScript(t, ape)
	for _, absent := range [][]byte{
		[]byte("case \"$k\" in\nLinux*)"),
		[]byte("case \"$k\" in\nFreeBSD*|OpenBSD*|NetBSD*)"),
	} {
		if bytes.Contains(script, absent) {
			t.Fatalf("script contains disabled support block %q", absent)
		}
	}
	if !bytes.Contains(script, []byte("case \"$k\" in\nDarwin*)")) {
		t.Fatalf("script missing enabled Darwin support")
	}
}

func TestAPEShellHasExplicitAssimilateGuards(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Loaders: DarwinLoaders{
			AMD64: []byte("amd64-loader-gz"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	script := apeShellScript(t, ape)
	for _, want := range [][]byte{
		[]byte("[ x\"$1\" != x--assimilate ] && [ x\"$k\" != xDarwin ] && type ape >/dev/null 2>&1"),
		[]byte("if [ x\"$1\" = x--assimilate ]; then\n      exec 7<> \"$o\" || exit 121"),
		[]byte("printf '"),
		[]byte("printf \"$e_amd64\" >&7\n"),
		[]byte("if [ x\"$1\" = x--assimilate ]; then\n      dd if=\"$o\" bs=1 skip="),
		[]byte("conv=notrunc 2>/dev/null || exit"),
	} {
		if !bytes.Contains(script, want) {
			t.Fatalf("script missing assimilate fragment %q", want)
		}
	}
}

func TestAPEShellLoaderCacheIsVersionedAndSafe(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Loaders: DarwinLoaders{
			AMD64: []byte("amd64-loader-gz"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	script := apeShellScript(t, ape)
	for _, want := range [][]byte{
		[]byte("t=\"${TMPDIR:-${HOME:-.}}/.ape-gosmo1\""),
		[]byte("t=\"$t-x86_64-"),
		[]byte("mkdir -p \"${t%/*}\" || exit"),
		[]byte("[ -x \"$t\" ] && exec \"$t\" \"$o\" \"$@\""),
		[]byte("gzip -dc >\"$t.$$\" || exit"),
	} {
		if !bytes.Contains(script, want) {
			t.Fatalf("script missing loader cache fragment %q", want)
		}
	}
	if bytes.Contains(script, []byte(".ape-go-$(uname -m")) {
		t.Fatalf("script still uses generic uname-based loader cache")
	}
}

func TestAPEPrintfHeadersTrackDiscoveryAndAssimilation(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{
			{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64},
			{ELF: minimalELF(t, elfMachineARM64), Arch: sys.ARM64},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	script := apeShellScript(t, ape)
	if got := bytes.Count(script, []byte("' >/dev/null 2>&1\n")); got != 2 {
		t.Fatalf("discovery printf headers = %d, want 2", got)
	}
	if got := bytes.Count(script, []byte("printf '")); got != 2 {
		t.Fatalf("literal printf ELF headers = %d, want 2", got)
	}
	if got := bytes.Count(script, []byte("\" >&7\n")); got != 4 {
		t.Fatalf("assimilation variable printf headers = %d, want 4", got)
	}
	headers := FindPrintfELFHeaders(ape)
	if len(headers) != 2 {
		t.Fatalf("printf ELF headers = %d, want 2", len(headers))
	}
}

func TestAPEDBGMagicAndCustomShell(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs:      []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		DebugMagic:  true,
		CustomShell: "GOSMO_CUSTOM=1\nexport GOSMO_CUSTOM",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(ape, []byte("APEDBG='\n")) {
		t.Fatalf("bad debug magic: %q", ape[:8])
	}
	script := apeShellScript(t, ape)
	custom := []byte("# custom shell code\nGOSMO_CUSTOM=1\nexport GOSMO_CUSTOM\n")
	if !bytes.Contains(script, custom) {
		t.Fatalf("script missing custom shell block")
	}
	if bytes.Index(script, custom) > bytes.Index(script, []byte("o=${0:-$PWD/a.out}")) {
		t.Fatalf("custom shell block should run before path discovery")
	}
}

func TestInspectAndDumpPrologue(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs:      []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		CustomShell: "GOSMO_CUSTOM=1",
	})
	if err != nil {
		t.Fatal(err)
	}
	info, err := Inspect(ape)
	if err != nil {
		t.Fatal(err)
	}
	if info.ShellOffset == 0 || len(info.PrintfELFHeaders) != 1 || !info.HasCustomShell {
		t.Fatalf("bad inspect info: %#v", info)
	}
	prologue, err := DumpPrologue(ape)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(prologue, []byte("GOSMO_CUSTOM=1")) ||
		!bytes.Contains(prologue, []byte("printf '")) {
		t.Fatalf("dumped prologue missing expected content")
	}
}

func TestDarwinARM64AssimilateUsesEmbeddedLoader(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: minimalELF(t, elfMachineARM64), Arch: sys.ARM64}},
		Loaders: DarwinLoaders{
			ARM64: []byte("arm64-loader-gz"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	script := apeShellScript(t, ape)
	for _, want := range [][]byte{
		[]byte("if [ x\"$1\" = x--assimilate ]; then\n      dd if=\"$o\" bs=1 skip="),
		[]byte("dd if=\"$t.$$\" of=\"$o\" bs=1 conv=notrunc"),
		[]byte("t=\"${TMPDIR:-${HOME:-.}}/.ape-gosmo1\""),
		[]byte("t=\"$t-arm64-"),
	} {
		if !bytes.Contains(script, want) {
			t.Fatalf("script missing Darwin arm64 assimilate fragment %q", want)
		}
	}
	if bytes.Contains(script, []byte("LOADER_ARM64_OFFSET")) {
		t.Fatalf("arm64 loader offset placeholder was not patched")
	}
}

func TestUnixOnlyAPEUsesDeterministicHeredoc(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs:  []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Support: SupportUnix | SupportXNU,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(ape[:0x80], []byte(": <<'justine")) {
		t.Fatalf("Unix-only prologue missing deterministic heredoc: %q", ape[:0x80])
	}
}

func TestUnixOnlyAPEUsesJartsrAndAvoidsEarlyNUL(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs:  []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Support: SupportUnix | SupportXNU,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(ape, []byte("jartsr='\n")) {
		t.Fatalf("bad Unix-only magic: %q", ape[:8])
	}
	if bytes.Contains(ape[:4096], []byte{0}) {
		t.Fatalf("Unix-only prologue contains NUL in first 4096 bytes")
	}
	if bytes.Contains(ape[:4096], []byte("PE\x00\x00")) {
		t.Fatalf("Unix-only prologue should not contain PE header")
	}
	if _, ok := FindShellScriptOffset(ape); !ok {
		t.Fatalf("Unix-only prologue missing APE shell marker")
	}
}

func TestAutoStrategyPreservesAPEContainer(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs:   []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Strategy: StrategyAuto,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasAPEMagic(ape) {
		t.Fatalf("auto strategy did not produce APE magic: %q", ape[:8])
	}
}

func TestApelinkStrategyChoosesBySupportVector(t *testing.T) {
	tests := []struct {
		name    string
		inputs  []Input
		support SupportVector
		want    Strategy
	}{
		{
			name:    "single unix only chooses elf",
			inputs:  []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
			support: SupportUnix,
			want:    StrategyELF,
		},
		{
			name:    "single xnu only chooses macho",
			inputs:  []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
			support: SupportXNU,
			want:    StrategyMacho,
		},
		{
			name:    "single windows xnu chooses pe",
			inputs:  []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
			support: SupportWindows | SupportXNU,
			want:    StrategyPE,
		},
		{
			name: "fat chooses ape",
			inputs: []Input{
				{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64},
				{ELF: minimalELF(t, elfMachineARM64), Arch: sys.ARM64},
			},
			support: SupportUnix,
			want:    StrategyAPE,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := chooseStrategy(BuildConfig{
				Inputs:   tt.inputs,
				Support:  tt.support,
				Strategy: StrategyApelink,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("strategy = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestELFStrategyReturnsSingleELFInput(t *testing.T) {
	elf := minimalELF(t, elfMachineAMD64)
	out, err := Build(BuildConfig{
		Inputs:   []Input{{ELF: elf, Arch: sys.AMD64}},
		Support:  SupportUnix,
		Strategy: StrategyELF,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, elf) {
		t.Fatalf("elf strategy changed input: got %d bytes, want %d", len(out), len(elf))
	}
	if bytes.HasPrefix(out, []byte("MZqFpD='")) || bytes.HasPrefix(out, []byte("jartsr='")) {
		t.Fatalf("elf strategy produced APE magic")
	}
}

func TestApelinkUnixOnlyBuildsELF(t *testing.T) {
	out, err := Build(BuildConfig{
		Inputs:   []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Support:  SupportUnix,
		Strategy: StrategyApelink,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, []byte(elfMagic)) {
		t.Fatalf("apelink unix-only output magic = %q, want ELF", out[:4])
	}
}

func TestPEStrategyRequiresRealApePE(t *testing.T) {
	_, err := Build(BuildConfig{
		Inputs:   []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Strategy: StrategyPE,
	})
	if err == nil {
		t.Fatalf("PE strategy unexpectedly succeeded without ape_pe")
	}
	if !bytes.Contains([]byte(err.Error()), []byte("ape_pe")) {
		t.Fatalf("PE strategy error = %v, want ape_pe", err)
	}
}

func TestPEStrategyUsesRealApePE(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs:   []Input{{ELF: minimalELFWithPE(t), Arch: sys.AMD64}},
		Strategy: StrategyPE,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := binary.LittleEndian.Uint32(ape[dosELfanewOffset:]); got != expectedTestPELfanew(t) {
		t.Fatalf("e_lfanew = %#x, want %#x", got, expectedTestPELfanew(t))
	}
}

func TestMachoStrategyIsExplicitlyUnsupported(t *testing.T) {
	_, err := Build(BuildConfig{
		Inputs:   []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Strategy: StrategyMacho,
	})
	if err == nil {
		t.Fatalf("Macho strategy unexpectedly succeeded")
	}
	if !bytes.Contains([]byte(err.Error()), []byte("not implemented")) {
		t.Fatalf("Macho strategy error = %v, want not implemented", err)
	}
}

func TestMachoHeaderMatchesGenerateMachoShape(t *testing.T) {
	elf := minimalELFWithMachoShape(t)
	payloadOffset := uint64(HeaderSize)
	macho := makeMachoHeader(elf, payloadOffset, 0, 0x400000)
	info := parseMachoInfo(t, macho)
	if info.magic != machoMagic64 {
		t.Fatalf("macho magic = %#x, want %#x", info.magic, machoMagic64)
	}
	if info.cpu != machoCPUTypeX64 || info.subcpu != machoCPUSubtypeX64 {
		t.Fatalf("macho cpu = %#x/%#x", info.cpu, info.subcpu)
	}
	if info.flags != machoFlagNoUndefs {
		t.Fatalf("macho flags = %#x, want %#x", info.flags, machoFlagNoUndefs)
	}
	if len(info.segments) != 3 {
		t.Fatalf("segments = %#v, want PAGEZERO + 2 PT_LOAD segments", info.segments)
	}
	if info.segments[0].name != "__PAGEZERO" || info.segments[0].vmsize != 0x200000 {
		t.Fatalf("bad PAGEZERO segment: %#v", info.segments[0])
	}
	if info.segments[1].name != "__APE0" || info.segments[1].fileoff != payloadOffset || info.segments[1].initprot != machoProtRead|machoProtExec {
		t.Fatalf("bad first PT_LOAD segment: %#v", info.segments[1])
	}
	if info.segments[2].name != "__APE1" || info.segments[2].fileoff != payloadOffset+0x2000 || info.segments[2].initprot != machoProtRead|machoProtWrite {
		t.Fatalf("bad second PT_LOAD segment: %#v", info.segments[2])
	}
	if info.threadFlavor != machoThreadAMD64 || info.threadCount != 42 {
		t.Fatalf("bad unixthread flavor/count: %d/%d", info.threadFlavor, info.threadCount)
	}
	if info.rip != 0x401234 {
		t.Fatalf("macho entry rip = %#x, want _apple", info.rip)
	}
	if info.uuid == ([16]byte{}) {
		t.Fatalf("macho UUID was not populated")
	}
	macho2 := makeMachoHeader(elf, payloadOffset, 0, 0x400000)
	if !bytes.Equal(macho, macho2) {
		t.Fatalf("macho header is not deterministic")
	}
}

func TestMachoHeaderUsesThirdPassFileSkew(t *testing.T) {
	elf := minimalELFWithNonZeroLoad(t)
	p := mustPlanSinglePayload(t, elf, sys.AMD64)
	macho := makeMachoHeader(elf, p.Offset, p.MinLoad, 0x401000)
	info := parseMachoInfo(t, macho)
	if len(info.segments) != 2 {
		t.Fatalf("segments = %#v, want PAGEZERO + 1 PT_LOAD segment", info.segments)
	}
	if got, want := info.segments[1].fileoff, p.Offset; got != want {
		t.Fatalf("macho PT_LOAD fileoff = %#x, want relocated payload offset %#x", got, want)
	}
}

func TestMachoHeaderFallsBackToELFEntry(t *testing.T) {
	elf := minimalELF(t, elfMachineAMD64)
	macho := makeMachoHeader(elf, HeaderSize, 0, 0x400000)
	info := parseMachoInfo(t, macho)
	if info.rip != 0x400000 {
		t.Fatalf("macho entry rip = %#x, want ELF entry fallback", info.rip)
	}
}

func TestPrintfELFHeadersAreAssimilateCompatible(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{
			{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64},
			{ELF: minimalELF(t, elfMachineARM64), Arch: sys.ARM64},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	headers := FindPrintfELFHeaders(ape)
	if len(headers) < 2 {
		t.Fatalf("decoded printf ELF headers = %d, want at least 2", len(headers))
	}
	wantMachines := map[uint16]bool{
		elfMachineAMD64: false,
		elfMachineARM64: false,
	}
	for _, h := range headers {
		if _, ok := wantMachines[h.Machine]; !ok {
			t.Fatalf("unexpected e_machine 0x%x", h.Machine)
		}
		if h.Offset >= 8192 {
			t.Fatalf("printf header at %d, want first 8192 bytes", h.Offset)
		}
		if h.Phoff < HeaderSize {
			t.Fatalf("e_phoff = %d, want file-absolute payload offset", h.Phoff)
		}
		if h.Phnum == 0 {
			t.Fatalf("e_phnum is zero for machine 0x%x", h.Machine)
		}
		wantMachines[h.Machine] = true
	}
	for machine, found := range wantMachines {
		if !found {
			t.Fatalf("missing printf ELF header for machine 0x%x", machine)
		}
	}
}

func TestFatAPEUnixExtractionUsesExactPayloadRanges(t *testing.T) {
	amd64ELF := minimalELF(t, elfMachineAMD64)
	arm64ELF := minimalELF(t, elfMachineARM64)
	ape, err := Build(BuildConfig{
		Inputs: []Input{
			{ELF: amd64ELF, Arch: sys.AMD64},
			{ELF: arm64ELF, Arch: sys.ARM64},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ape[:HeaderSize], []byte("tail -c")) {
		t.Fatalf("fat APE must not extract payloads with tail-to-EOF")
	}
	spans := ParseDDSpans(ape[:HeaderSize])
	layout, err := planLayout([]Input{
		{ELF: amd64ELF, Arch: sys.AMD64},
		{ELF: arm64ELF, Arch: sys.ARM64},
	}, HeaderSize, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[uint64]uint64{
		layout.Payloads[0].Offset: layout.Payloads[0].Size,
		layout.Payloads[1].Offset: layout.Payloads[1].Size,
	}
	for _, span := range spans {
		if size, ok := want[span.Offset]; ok && span.Size == size {
			delete(want, span.Offset)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing exact payload dd spans: %#v; got %#v", want, spans)
	}
}

func TestDDSpanParserAcceptsGeneratedAndHistoricalForms(t *testing.T) {
	script := []byte(`
dd if="$o" of="$t" bs=1 skip=131072 count=4096 2>/dev/null || exit
dd if="$o" count='8192' skip="32" bs=64 conv=notrunc 2>/dev/null ||exit
dd if="$o" skip=4 bs=512 count=3 2>/dev/null | gzip -dc >"$t.$$" || exit
`)
	spans := ParseDDSpans(script)
	want := []DDSpan{
		{Offset: 131072, Size: 4096, BS: 1, Skip: 131072, Count: 4096},
		{Offset: 2048, Size: 524288, BS: 64, Skip: 32, Count: 8192},
		{Offset: 2048, Size: 1536, BS: 512, Skip: 4, Count: 3},
	}
	if len(spans) != len(want) {
		t.Fatalf("spans = %#v, want %#v", spans, want)
	}
	for i := range want {
		if spans[i] != want[i] {
			t.Fatalf("span %d = %#v, want %#v", i, spans[i], want[i])
		}
	}
}

func TestAPEShellErrorMessagesUseProgramAndMachine(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
	})
	if err != nil {
		t.Fatal(err)
	}
	script := apeShellScript(t, ape)
	if got := bytes.Count(script, []byte("this ape program lacks $m support for $k")); got < 2 {
		t.Fatalf("machine-specific error messages = %d, want at least 2", got)
	}
	if !bytes.Contains(script, []byte("echo \"$0: this ape program lacks $m support for $k\" >&2")) {
		t.Fatalf("script missing final $0/$m failure message")
	}
}

func TestShellBuilderUniformExitGuards(t *testing.T) {
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}},
		Loaders: DarwinLoaders{
			AMD64: []byte("amd64-loader-gz"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	script := apeShellScript(t, ape)
	if bytes.Contains(script, []byte("||exit")) {
		t.Fatalf("script contains non-uniform ||exit spelling")
	}
	for _, want := range [][]byte{
		[]byte("chmod +x \"$t\" || exit"),
		[]byte("rm -f \"$t.$$\" || exit"),
	} {
		if !bytes.Contains(script, want) {
			t.Fatalf("script missing guarded command %q", want)
		}
	}
}

func TestPatchDecimalPlaceholderReplacesAllOccurrences(t *testing.T) {
	buf := []byte("skip=PLACEHOLDER count=PLACEHOLDER done")
	if got := patchDecimalPlaceholder(buf, "PLACEHOLDER", 123); got != 2 {
		t.Fatalf("patched placeholders = %d, want 2", got)
	}
	if want := "skip=123         count=123         done"; string(buf) != want {
		t.Fatalf("patched buffer = %q, want %q", buf, want)
	}
}

func TestPadAPEHeaderSkipsReservedRanges(t *testing.T) {
	header := make([]byte, 16)
	header[6] = 'X'
	padAPEHeader(header, 2, len(header), []reservedRange{{start: 8, end: 12}})
	for i := 2; i < len(header); i++ {
		switch {
		case i >= 8 && i < 12:
			if header[i] != 0 {
				t.Fatalf("reserved byte %d = %#x, want NUL", i, header[i])
			}
		case i == 6:
			if header[i] != 'X' {
				t.Fatalf("existing byte was overwritten")
			}
		case header[i] != '\n':
			t.Fatalf("padded byte %d = %#x, want newline", i, header[i])
		}
	}
}

func TestMachineAliasesIncludeBSDAndCommonNames(t *testing.T) {
	amd64 := machineIf(sys.AMD64, "")
	for _, want := range []string{"x86_64", "amd64", "x64"} {
		if !bytes.Contains([]byte(amd64), []byte(want)) {
			t.Fatalf("amd64 aliases missing %q in %q", want, amd64)
		}
	}
	arm64 := machineIf(sys.ARM64, "")
	for _, want := range []string{"aarch64", "arm64", "arm64e", "evbarm", "earmv8hf"} {
		if !bytes.Contains([]byte(arm64), []byte(want)) {
			t.Fatalf("arm64 aliases missing %q in %q", want, arm64)
		}
	}
}

func TestPrintfEscapingUsesOctalOnly(t *testing.T) {
	var script shellBuilder
	layout, err := planLayout([]Input{{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64}}, HeaderSize, nil)
	if err != nil {
		t.Fatal(err)
	}
	writePrintfELFHeaderVariables(&script, layout.Payloads)
	line := script.Bytes()
	if bytes.Contains(line, []byte("\x7fELF")) {
		t.Fatalf("printf header contains raw ELF magic")
	}
	if !bytes.Contains(line, []byte("\\177\\105\\114\\106")) {
		t.Fatalf("printf header missing octal-escaped ELF magic: %q", line[:64])
	}
}

func TestPlanLayoutAlignsEachPayloadForArchitecture(t *testing.T) {
	layout, err := planLayout([]Input{
		{ELF: minimalELF(t, elfMachineAMD64), Arch: sys.AMD64},
		{ELF: minimalELF(t, elfMachineARM64), Arch: sys.ARM64},
	}, HeaderSize, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Payloads) != 2 {
		t.Fatalf("payloads = %d, want 2", len(layout.Payloads))
	}
	if got := layout.Payloads[0].Offset % pageSize4K; got != 0 {
		t.Fatalf("amd64 payload offset alignment = %d, want 0", got)
	}
	if got := layout.Payloads[1].Offset % pageSize16K; got != 0 {
		t.Fatalf("arm64 payload offset alignment = %d, want 0", got)
	}
	if layout.Payloads[1].Offset < layout.Payloads[0].Offset+layout.Payloads[0].Size {
		t.Fatalf("payloads overlap: %#v", layout.Payloads)
	}
}

func TestThirdPassLayoutCopiesLoadImageAndRelocatesOffsets(t *testing.T) {
	elf := minimalELFWithNonZeroLoad(t)
	layout, err := planLayout([]Input{{ELF: elf, Arch: sys.AMD64}}, HeaderSize, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := layout.Payloads[0]
	if p.MinLoad != 0x1000 || p.MaxLoad != 0x3000 {
		t.Fatalf("load range = %#x..%#x, want 0x1000..0x3000", p.MinLoad, p.MaxLoad)
	}
	if p.Size != 0x2000 || len(p.Image) != 0x2000 {
		t.Fatalf("payload image size = %d/%d, want 0x2000", p.Size, len(p.Image))
	}
	if p.Offset&(pageSize4K-1) != p.MinLoad&(pageSize4K-1) {
		t.Fatalf("ELF congruence broken: offset=%#x minload=%#x", p.Offset, p.MinLoad)
	}
	ape, err := Build(BuildConfig{
		Inputs: []Input{{ELF: elf, Arch: sys.AMD64}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ape, []byte("BEFORE_LOAD")) {
		t.Fatalf("non-load prefix was copied into final payload")
	}
	if !bytes.Contains(ape[p.Offset:p.Offset+p.Size], []byte("LOAD_IMAGE")) {
		t.Fatalf("load image bytes were not copied")
	}
	phoffInImage := uint64(0x1040) - p.MinLoad
	if got := binary.LittleEndian.Uint64(ape[p.Offset+phoffInImage+8:]); got != p.Offset {
		t.Fatalf("PT_LOAD p_offset = %#x, want final offset %#x", got, p.Offset)
	}
	headers := FindPrintfELFHeaders(ape)
	if len(headers) == 0 {
		t.Fatalf("missing printf ELF header")
	}
	if got, want := headers[0].Phoff, p.Offset+0x1040-p.MinLoad; got != want {
		t.Fatalf("printf e_phoff = %#x, want %#x", got, want)
	}
}

func TestThirdPassPEPayloadUses64KAlignment(t *testing.T) {
	layout, err := planLayout([]Input{{ELF: minimalELFWithPE(t), Arch: sys.AMD64}}, HeaderSize, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := (layout.Payloads[0].Offset - layout.Payloads[0].MinLoad) & 0xffff; got != 0 {
		t.Fatalf("PE file skew alignment = %#x, want 64 KiB aligned", got)
	}
}

func TestThirdPassRejectsProgramHeadersOutsideLoadImage(t *testing.T) {
	elf := minimalELFWithNonZeroLoad(t)
	copy(elf[0x200:], elf[0x1040:0x1040+56])
	binary.LittleEndian.PutUint64(elf[32:], 0x200)
	_, err := planLayout([]Input{{ELF: elf, Arch: sys.AMD64}}, HeaderSize, nil)
	if err == nil {
		t.Fatalf("planLayout unexpectedly accepted PHDR outside PT_LOAD image")
	}
	if !bytes.Contains([]byte(err.Error()), []byte("program header table is outside PT_LOAD")) {
		t.Fatalf("error = %v, want PHDR range error", err)
	}
}

func TestZipAssetsArePreservedAfterLoadImage(t *testing.T) {
	elf := minimalELFWithZip(t, map[string]string{
		"assets/config.json": `{"ok":true}`,
		".symtab":            "debug-symbols",
	})
	layout, err := planLayout([]Input{{ELF: elf, Arch: sys.AMD64}}, HeaderSize, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(layout.Assets); got != 1 {
		t.Fatalf("assets = %d, want 1 non-.symtab asset", got)
	}
	if got, want := layout.Size, payloadsEnd(layout.Payloads)+zipAssetsSize(layout.Assets); got != want {
		t.Fatalf("layout size = %#x, want payload end + zip assets %#x", got, want)
	}
	ape, err := Build(BuildConfig{Inputs: []Input{{ELF: elf, Arch: sys.AMD64}}})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ape, []byte("debug-symbols")) {
		t.Fatalf("generic .symtab asset was preserved")
	}
	zipFiles := readZipFiles(t, ape)
	if got := zipFiles["assets/config.json"]; got != `{"ok":true}` {
		t.Fatalf("zip asset content = %q", got)
	}
	if _, ok := zipFiles[".symtab"]; ok {
		t.Fatalf(".symtab unexpectedly present in final zip")
	}
	eocd := mustFindZipEOCD(t, ape)
	cdirOff := binary.LittleEndian.Uint32(ape[eocd+16 : eocd+20])
	localOff := binary.LittleEndian.Uint32(ape[cdirOff+42 : cdirOff+46])
	if uint64(localOff) != payloadsEnd(layout.Payloads) {
		t.Fatalf("central directory local offset = %#x, want final asset offset %#x", localOff, payloadsEnd(layout.Payloads))
	}
	if binary.LittleEndian.Uint32(ape[localOff:localOff+4]) != zipLocalFileMagic {
		t.Fatalf("central directory local offset does not point at local file header")
	}
}

func TestZipAssetsDeduplicateAcrossInputs(t *testing.T) {
	amd64ELF := minimalELFWithZip(t, map[string]string{"asset.txt": "same"})
	arm64ELF := minimalELFWithZipForMachine(t, elfMachineARM64, map[string]string{"asset.txt": "same"})
	ape, err := Build(BuildConfig{Inputs: []Input{
		{ELF: amd64ELF, Arch: sys.AMD64},
		{ELF: arm64ELF, Arch: sys.ARM64},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := readZipFiles(t, ape)["asset.txt"]; got != "same" {
		t.Fatalf("deduplicated asset content = %q", got)
	}
	eocd := mustFindZipEOCD(t, ape)
	if got := binary.LittleEndian.Uint16(ape[eocd+10 : eocd+12]); got != 1 {
		t.Fatalf("zip central directory records = %d, want 1", got)
	}
}

func TestZipAssetsRejectConflictingDuplicates(t *testing.T) {
	_, err := Build(BuildConfig{Inputs: []Input{
		{ELF: minimalELFWithZip(t, map[string]string{"asset.txt": "one"}), Arch: sys.AMD64},
		{ELF: minimalELFWithZipForMachine(t, elfMachineARM64, map[string]string{"asset.txt": "two"}), Arch: sys.ARM64},
	}})
	if err == nil {
		t.Fatalf("Build unexpectedly accepted conflicting duplicate zip assets")
	}
	if !bytes.Contains([]byte(err.Error()), []byte("same ZIP path")) {
		t.Fatalf("error = %v, want duplicate ZIP path error", err)
	}
}

func TestZipAssetsRejectCorruptEOCD(t *testing.T) {
	elf := minimalELFWithZip(t, map[string]string{"asset.txt": "ok"})
	eocd := mustFindZipEOCD(t, elf)
	elf[eocd+20] = 1 // claims a comment byte after EOF
	_, err := Build(BuildConfig{Inputs: []Input{{ELF: elf, Arch: sys.AMD64}}})
	if err == nil {
		t.Fatalf("Build unexpectedly accepted corrupt zip eocd")
	}
	if !bytes.Contains([]byte(err.Error()), []byte("zip eocd not found")) {
		t.Fatalf("error = %v, want corrupt eocd error", err)
	}
}

func TestZipAssetsRejectZIP64AndSplitArchives(t *testing.T) {
	zip64 := minimalELFWithZip(t, map[string]string{"asset.txt": "ok"})
	eocd := mustFindZipEOCD(t, zip64)
	binary.LittleEndian.PutUint16(zip64[eocd+10:eocd+12], 0xffff)
	if _, err := Build(BuildConfig{Inputs: []Input{{ELF: zip64, Arch: sys.AMD64}}}); err == nil {
		t.Fatalf("Build unexpectedly accepted ZIP64 eocd sentinel")
	} else if !bytes.Contains([]byte(err.Error()), []byte("ZIP64")) {
		t.Fatalf("error = %v, want ZIP64 error", err)
	}

	split := minimalELFWithZip(t, map[string]string{"asset.txt": "ok"})
	eocd = mustFindZipEOCD(t, split)
	binary.LittleEndian.PutUint16(split[eocd+4:eocd+6], 1)
	if _, err := Build(BuildConfig{Inputs: []Input{{ELF: split, Arch: sys.AMD64}}}); err == nil {
		t.Fatalf("Build unexpectedly accepted split zip archive")
	} else if !bytes.Contains([]byte(err.Error()), []byte("split ZIP")) {
		t.Fatalf("error = %v, want split ZIP error", err)
	}
}

func TestZipAssetsWriteMultipleCentralDirectoryOffsets(t *testing.T) {
	elf := minimalELFWithZip(t, map[string]string{
		"a.txt": "alpha",
		"b.txt": "bravo",
	})
	layout, err := planLayout([]Input{{ELF: elf, Arch: sys.AMD64}}, HeaderSize, nil)
	if err != nil {
		t.Fatal(err)
	}
	ape, err := Build(BuildConfig{Inputs: []Input{{ELF: elf, Arch: sys.AMD64}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := readZipFiles(t, ape); got["a.txt"] != "alpha" || got["b.txt"] != "bravo" {
		t.Fatalf("zip files = %#v, want both preserved", got)
	}
	eocd := mustFindZipEOCD(t, ape)
	if got := binary.LittleEndian.Uint16(ape[eocd+10 : eocd+12]); got != 2 {
		t.Fatalf("zip central directory records = %d, want 2", got)
	}
	cdirSize := uint64(binary.LittleEndian.Uint32(ape[eocd+12 : eocd+16]))
	cdirOff := uint64(binary.LittleEndian.Uint32(ape[eocd+16 : eocd+20]))
	var localOffsets []uint64
	for pos := cdirOff; pos < cdirOff+cdirSize; {
		if binary.LittleEndian.Uint32(ape[pos:pos+4]) != zipCentralFileMagic {
			t.Fatalf("bad central directory magic at %#x", pos)
		}
		localOffsets = append(localOffsets, uint64(binary.LittleEndian.Uint32(ape[pos+42:pos+46])))
		nameLen := uint64(binary.LittleEndian.Uint16(ape[pos+28 : pos+30]))
		extraLen := uint64(binary.LittleEndian.Uint16(ape[pos+30 : pos+32]))
		commentLen := uint64(binary.LittleEndian.Uint16(ape[pos+32 : pos+34]))
		pos += zipCentralMinSize + nameLen + extraLen + commentLen
	}
	if len(localOffsets) != 2 {
		t.Fatalf("central directory offsets = %#v, want 2 entries", localOffsets)
	}
	if localOffsets[0] != payloadsEnd(layout.Payloads) {
		t.Fatalf("first local offset = %#x, want payload end %#x", localOffsets[0], payloadsEnd(layout.Payloads))
	}
	if localOffsets[1] <= localOffsets[0] {
		t.Fatalf("local offsets were not rewritten monotonically: %#v", localOffsets)
	}
}

func minimalELF(t *testing.T, machine uint16) []byte {
	t.Helper()
	const phoff = 64
	elf := make([]byte, 4096)
	copy(elf[0:4], elfMagic)
	elf[4] = elfClass64
	elf[5] = elfDataLSB
	elf[6] = 1
	binary.LittleEndian.PutUint16(elf[16:], 2)
	binary.LittleEndian.PutUint16(elf[18:], machine)
	binary.LittleEndian.PutUint32(elf[20:], 1)
	binary.LittleEndian.PutUint64(elf[24:], 0x400000)
	binary.LittleEndian.PutUint64(elf[32:], phoff)
	binary.LittleEndian.PutUint16(elf[52:], 64)
	binary.LittleEndian.PutUint16(elf[54:], 56)
	binary.LittleEndian.PutUint16(elf[56:], 1)

	binary.LittleEndian.PutUint32(elf[phoff:], 1)   // PT_LOAD
	binary.LittleEndian.PutUint32(elf[phoff+4:], 5) // PF_R|PF_X
	binary.LittleEndian.PutUint64(elf[phoff+8:], 0)
	binary.LittleEndian.PutUint64(elf[phoff+16:], 0x400000)
	binary.LittleEndian.PutUint64(elf[phoff+32:], 4096)
	binary.LittleEndian.PutUint64(elf[phoff+40:], 4096)
	binary.LittleEndian.PutUint64(elf[phoff+48:], 4096)
	return elf
}

func minimalELFWithNonZeroLoad(t *testing.T) []byte {
	t.Helper()
	elf := make([]byte, 0x4000)
	copy(elf, minimalELF(t, elfMachineAMD64))
	copy(elf[0x200:], []byte("BEFORE_LOAD"))
	copy(elf[0x1800:], []byte("LOAD_IMAGE"))
	const phoff = 0x1040
	binary.LittleEndian.PutUint64(elf[32:], phoff)
	binary.LittleEndian.PutUint16(elf[56:], 1)
	copy(elf[phoff:], make([]byte, 56))
	binary.LittleEndian.PutUint32(elf[phoff:], 1)   // PT_LOAD
	binary.LittleEndian.PutUint32(elf[phoff+4:], 5) // PF_R|PF_X
	binary.LittleEndian.PutUint64(elf[phoff+8:], 0x1000)
	binary.LittleEndian.PutUint64(elf[phoff+16:], 0x401000)
	binary.LittleEndian.PutUint64(elf[phoff+32:], 0x2000)
	binary.LittleEndian.PutUint64(elf[phoff+40:], 0x2000)
	binary.LittleEndian.PutUint64(elf[phoff+48:], 0x1000)
	return elf
}

func minimalELFWithZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	return minimalELFWithZipForMachine(t, elfMachineAMD64, files)
}

func minimalELFWithZipForMachine(t *testing.T, machine uint16, files map[string]string) []byte {
	t.Helper()
	zipData := makeTestZip(t, files)
	const (
		zipOff   = 0x5000
		shstrOff = 0x3000
		shoff    = 0x3100
	)
	zipData = rebaseTestZip(t, zipData, zipOff)
	elf := make([]byte, zipOff+len(zipData))
	copy(elf, minimalELF(t, machine))
	copy(elf[zipOff:], zipData)
	shstr := []byte("\x00.zip\x00.shstrtab\x00")
	copy(elf[shstrOff:], shstr)

	zipSh := shoff + 64
	binary.LittleEndian.PutUint32(elf[zipSh:], 1)   // sh_name ".zip"
	binary.LittleEndian.PutUint32(elf[zipSh+4:], 1) // SHT_PROGBITS
	binary.LittleEndian.PutUint64(elf[zipSh+24:], zipOff)
	binary.LittleEndian.PutUint64(elf[zipSh+32:], uint64(len(zipData)))

	shstrSh := shoff + 2*64
	binary.LittleEndian.PutUint32(elf[shstrSh:], 6)   // sh_name ".shstrtab"
	binary.LittleEndian.PutUint32(elf[shstrSh+4:], 3) // SHT_STRTAB
	binary.LittleEndian.PutUint64(elf[shstrSh+24:], shstrOff)
	binary.LittleEndian.PutUint64(elf[shstrSh+32:], uint64(len(shstr)))

	binary.LittleEndian.PutUint64(elf[40:], shoff)
	binary.LittleEndian.PutUint16(elf[58:], 64)
	binary.LittleEndian.PutUint16(elf[60:], 3)
	binary.LittleEndian.PutUint16(elf[62:], 2)
	return elf
}

func rebaseTestZip(t *testing.T, zipData []byte, base uint64) []byte {
	t.Helper()
	rebased := append([]byte(nil), zipData...)
	eocd := mustFindZipEOCD(t, rebased)
	cdirSize := uint64(binary.LittleEndian.Uint32(rebased[eocd+12 : eocd+16]))
	cdirOff := uint64(binary.LittleEndian.Uint32(rebased[eocd+16 : eocd+20]))
	binary.LittleEndian.PutUint32(rebased[eocd+16:eocd+20], uint32(cdirOff+base))
	for pos := cdirOff; pos < cdirOff+cdirSize; {
		if binary.LittleEndian.Uint32(rebased[pos:pos+4]) != zipCentralFileMagic {
			t.Fatalf("bad central file magic at %#x", pos)
		}
		old := binary.LittleEndian.Uint32(rebased[pos+42 : pos+46])
		binary.LittleEndian.PutUint32(rebased[pos+42:pos+46], old+uint32(base))
		nameLen := uint64(binary.LittleEndian.Uint16(rebased[pos+28 : pos+30]))
		extraLen := uint64(binary.LittleEndian.Uint16(rebased[pos+30 : pos+32]))
		commentLen := uint64(binary.LittleEndian.Uint16(rebased[pos+32 : pos+34]))
		pos += zipCentralMinSize + nameLen + extraLen + commentLen
	}
	return rebased
}

func makeTestZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sortStrings(names)
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(files[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sortStrings(ss []string) {
	for i := 1; i < len(ss); i++ {
		for j := i; j > 0 && ss[j] < ss[j-1]; j-- {
			ss[j], ss[j-1] = ss[j-1], ss[j]
		}
	}
}

const testPEOffset = 0x1200

func minimalELFWithPE(t *testing.T) []byte {
	t.Helper()
	elf := make([]byte, 0x5000)
	copy(elf, minimalELF(t, elfMachineAMD64))
	const (
		symtabOff = 0x3000
		strtabOff = 0x3100
		shoff     = 0x3200
		peVA      = 0x401200
	)
	writeTestPE(elf[testPEOffset:])
	copy(elf[strtabOff:], []byte("\x00ape_pe\x00"))
	binary.LittleEndian.PutUint32(elf[symtabOff+24:], 1)   // st_name ape_pe
	elf[symtabOff+24+4] = 0x11                             // STB_GLOBAL|STT_OBJECT
	binary.LittleEndian.PutUint16(elf[symtabOff+24+6:], 1) // st_shndx
	binary.LittleEndian.PutUint64(elf[symtabOff+24+8:], peVA)
	binary.LittleEndian.PutUint64(elf[symtabOff+24+16:], 24+240+40)

	// Section 1: allocated image section containing ape_pe.
	binary.LittleEndian.PutUint32(elf[shoff+64+4:], 1) // SHT_PROGBITS
	binary.LittleEndian.PutUint64(elf[shoff+64+8:], 6) // SHF_ALLOC|SHF_EXECINSTR
	binary.LittleEndian.PutUint64(elf[shoff+64+16:], 0x400000)
	binary.LittleEndian.PutUint64(elf[shoff+64+24:], 0)
	binary.LittleEndian.PutUint64(elf[shoff+64+32:], 0x2000)

	symSh := shoff + 2*64
	binary.LittleEndian.PutUint32(elf[symSh+4:], elfSectionSymtab)
	binary.LittleEndian.PutUint64(elf[symSh+24:], symtabOff)
	binary.LittleEndian.PutUint64(elf[symSh+32:], 48)
	binary.LittleEndian.PutUint32(elf[symSh+40:], 3) // sh_link -> strtab
	binary.LittleEndian.PutUint32(elf[symSh+44:], 1) // sh_info
	binary.LittleEndian.PutUint64(elf[symSh+56:], 24)

	strSh := shoff + 3*64
	binary.LittleEndian.PutUint32(elf[strSh+4:], elfSectionStrtab)
	binary.LittleEndian.PutUint64(elf[strSh+24:], strtabOff)
	binary.LittleEndian.PutUint64(elf[strSh+32:], 8)

	binary.LittleEndian.PutUint64(elf[40:], shoff)
	binary.LittleEndian.PutUint16(elf[58:], 64)
	binary.LittleEndian.PutUint16(elf[60:], 4)
	binary.LittleEndian.PutUint64(elf[64+32:], 0x3000)
	binary.LittleEndian.PutUint64(elf[64+40:], 0x3000)
	return elf
}

func writeTestPE(pe []byte) {
	copy(pe[:4], []byte("PE\x00\x00"))
	binary.LittleEndian.PutUint16(pe[4:], peMachineAMD64)
	binary.LittleEndian.PutUint16(pe[6:], 1) // NumberOfSections
	binary.LittleEndian.PutUint16(pe[20:], 240)
	binary.LittleEndian.PutUint16(pe[22:], peFileExecutableImage|peFileLargeAddressAware)
	opt := pe[24:]
	binary.LittleEndian.PutUint16(opt[0:], peOptionalHeader64)
	opt[2] = 14
	opt[3] = 15
	binary.LittleEndian.PutUint32(opt[16:], 0x1000)      // AddressOfEntryPoint
	binary.LittleEndian.PutUint32(opt[20:], 0x1000)      // BaseOfCode
	binary.LittleEndian.PutUint64(opt[24:], 0x140000000) // ImageBase
	binary.LittleEndian.PutUint32(opt[32:], 0x1000)      // SectionAlignment
	binary.LittleEndian.PutUint32(opt[36:], 0x1000)      // FileAlignment
	binary.LittleEndian.PutUint16(opt[40:], 10)          // MajorOperatingSystemVersion
	binary.LittleEndian.PutUint16(opt[48:], 6)           // MajorSubsystemVersion
	binary.LittleEndian.PutUint32(opt[56:], 0x2000)      // SizeOfImage
	binary.LittleEndian.PutUint32(opt[60:], 0x1000)      // SizeOfHeaders
	binary.LittleEndian.PutUint16(opt[68:], peSubsystemWindowsCUI)
	binary.LittleEndian.PutUint64(opt[72:], 0x10000)
	binary.LittleEndian.PutUint64(opt[80:], 0x1000)
	binary.LittleEndian.PutUint32(opt[108:], 2) // NumberOfRvaAndSizes
	sect := pe[24+240:]
	copy(sect[:8], []byte(".text\x00\x00\x00"))
	binary.LittleEndian.PutUint32(sect[8:], 0x1000)
	binary.LittleEndian.PutUint32(sect[12:], 0x1000)
	binary.LittleEndian.PutUint32(sect[16:], 0x1000)
	binary.LittleEndian.PutUint32(sect[20:], 0x1000)
	binary.LittleEndian.PutUint32(sect[36:], peSectionCNTCode|peSectionCNTInitialized|0x60000000)
}

func expectedTestPELfanew(t *testing.T) uint32 {
	t.Helper()
	p := mustPlanSinglePayload(t, minimalELFWithPE(t), sys.AMD64)
	return uint32(p.Offset - p.MinLoad + testPEOffset)
}

func mustPlanSinglePayload(t *testing.T, elf []byte, arch sys.ArchFamily) payload {
	t.Helper()
	layout, err := planLayout([]Input{{ELF: elf, Arch: arch}}, HeaderSize, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Payloads) != 1 {
		t.Fatalf("payloads = %d, want 1", len(layout.Payloads))
	}
	return layout.Payloads[0]
}

func minimalELFWithMachoShape(t *testing.T) []byte {
	t.Helper()
	elf := make([]byte, 0x3800)
	copy(elf, minimalELF(t, elfMachineAMD64))
	const phoff = 64
	binary.LittleEndian.PutUint16(elf[56:], 2)
	second := phoff + 56
	binary.LittleEndian.PutUint32(elf[second:], 1)   // PT_LOAD
	binary.LittleEndian.PutUint32(elf[second+4:], 6) // PF_R|PF_W
	binary.LittleEndian.PutUint64(elf[second+8:], 0x2000)
	binary.LittleEndian.PutUint64(elf[second+16:], 0x402000)
	binary.LittleEndian.PutUint64(elf[second+32:], 0x1000)
	binary.LittleEndian.PutUint64(elf[second+40:], 0x2000)
	binary.LittleEndian.PutUint64(elf[second+48:], 0x1000)

	const (
		symtabOff = 0x3000
		strtabOff = 0x3100
		shoff     = 0x3200
	)
	copy(elf[strtabOff:], []byte("\x00_apple\x00_start\x00"))
	binary.LittleEndian.PutUint32(elf[symtabOff+24:], 1)          // st_name _apple
	elf[symtabOff+24+4] = 0x12                                    // STB_GLOBAL|STT_FUNC
	binary.LittleEndian.PutUint16(elf[symtabOff+24+6:], 1)        // st_shndx
	binary.LittleEndian.PutUint64(elf[symtabOff+24+8:], 0x401234) // st_value
	binary.LittleEndian.PutUint32(elf[symtabOff+48:], 8)          // st_name _start
	elf[symtabOff+48+4] = 0x12
	binary.LittleEndian.PutUint16(elf[symtabOff+48+6:], 1)
	binary.LittleEndian.PutUint64(elf[symtabOff+48+8:], 0x405678)

	// Section 1: dummy allocated text, Section 2: symtab, Section 3: strtab.
	binary.LittleEndian.PutUint32(elf[shoff+64+8:], 6) // SHF_ALLOC|SHF_EXECINSTR
	binary.LittleEndian.PutUint64(elf[shoff+64+16:], 0x400000)
	binary.LittleEndian.PutUint64(elf[shoff+64+24:], 0)
	binary.LittleEndian.PutUint64(elf[shoff+64+32:], 0x1000)

	symSh := shoff + 2*64
	binary.LittleEndian.PutUint32(elf[symSh+4:], elfSectionSymtab)
	binary.LittleEndian.PutUint64(elf[symSh+24:], symtabOff)
	binary.LittleEndian.PutUint64(elf[symSh+32:], 72)
	binary.LittleEndian.PutUint32(elf[symSh+40:], 3) // sh_link -> strtab
	binary.LittleEndian.PutUint32(elf[symSh+44:], 1) // sh_info
	binary.LittleEndian.PutUint64(elf[symSh+56:], 24)

	strSh := shoff + 3*64
	binary.LittleEndian.PutUint32(elf[strSh+4:], 3) // SHT_STRTAB
	binary.LittleEndian.PutUint64(elf[strSh+24:], strtabOff)
	binary.LittleEndian.PutUint64(elf[strSh+32:], 16)

	binary.LittleEndian.PutUint64(elf[40:], shoff)
	binary.LittleEndian.PutUint16(elf[58:], 64)
	binary.LittleEndian.PutUint16(elf[60:], 4)
	return elf
}

type machoTestInfo struct {
	magic        uint32
	cpu          uint32
	subcpu       uint32
	flags        uint32
	uuid         [16]byte
	threadFlavor uint32
	threadCount  uint32
	rip          uint64
	segments     []machoTestSegment
}

type machoTestSegment struct {
	name     string
	vmaddr   uint64
	vmsize   uint64
	fileoff  uint64
	filesize uint64
	maxprot  uint32
	initprot uint32
}

func parseMachoInfo(t *testing.T, macho []byte) machoTestInfo {
	t.Helper()
	if len(macho) < 32 {
		t.Fatalf("truncated macho")
	}
	info := machoTestInfo{
		magic:  binary.LittleEndian.Uint32(macho[0:4]),
		cpu:    binary.LittleEndian.Uint32(macho[4:8]),
		subcpu: binary.LittleEndian.Uint32(macho[8:12]),
		flags:  binary.LittleEndian.Uint32(macho[24:28]),
	}
	ncmds := int(binary.LittleEndian.Uint32(macho[16:20]))
	off := 32
	for i := 0; i < ncmds; i++ {
		if off+8 > len(macho) {
			t.Fatalf("truncated load command %d", i)
		}
		cmd := binary.LittleEndian.Uint32(macho[off : off+4])
		size := int(binary.LittleEndian.Uint32(macho[off+4 : off+8]))
		if size < 8 || off+size > len(macho) {
			t.Fatalf("bad load command %d size %d", i, size)
		}
		switch cmd {
		case machoLCSegment64:
			seg := machoTestSegment{
				name:     cstring(macho[off+8 : off+24]),
				vmaddr:   binary.LittleEndian.Uint64(macho[off+24 : off+32]),
				vmsize:   binary.LittleEndian.Uint64(macho[off+32 : off+40]),
				fileoff:  binary.LittleEndian.Uint64(macho[off+40 : off+48]),
				filesize: binary.LittleEndian.Uint64(macho[off+48 : off+56]),
				maxprot:  binary.LittleEndian.Uint32(macho[off+56 : off+60]),
				initprot: binary.LittleEndian.Uint32(macho[off+60 : off+64]),
			}
			info.segments = append(info.segments, seg)
		case machoLCUUID:
			copy(info.uuid[:], macho[off+8:off+24])
		case machoLCUnixThread:
			info.threadFlavor = binary.LittleEndian.Uint32(macho[off+8 : off+12])
			info.threadCount = binary.LittleEndian.Uint32(macho[off+12 : off+16])
			info.rip = binary.LittleEndian.Uint64(macho[off+16+16*8 : off+16+17*8])
		}
		off += size
	}
	return info
}

func apeShellScript(t *testing.T, ape []byte) []byte {
	t.Helper()
	off, ok := FindShellScriptOffset(ape)
	if !ok {
		t.Fatalf("missing APE shell script")
	}
	return ape[off:HeaderSize]
}

func hasAPEMagic(ape []byte) bool {
	return bytes.HasPrefix(ape, []byte("MZqFpD='\n")) ||
		bytes.HasPrefix(ape, []byte("jartsr='")) ||
		bytes.HasPrefix(ape, []byte("APEDBG='"))
}

func readZipFiles(t *testing.T, image []byte) map[string]string {
	t.Helper()
	eocd := mustFindZipEOCD(t, image)
	zr, err := zip.NewReader(bytes.NewReader(image), int64(eocd)+zipEOCDMinSize)
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string]string)
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		if closeErr := rc.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = string(data)
	}
	return files
}

func mustFindZipEOCD(t *testing.T, image []byte) uint64 {
	t.Helper()
	off, err := findZipEOCD(image)
	if err != nil {
		t.Fatal(err)
	}
	return off
}
