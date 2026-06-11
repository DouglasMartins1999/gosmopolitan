// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"bytes"
	"cmd/internal/objabi"
	"cmd/internal/sys"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// APE (Actually Portable Executable) format implementation
// Based on the specification at: ape/specification.md
//
// APE creates polyglot executables that work on multiple OSes:
// - Windows: Uses PE header starting with MZ magic
// - Linux: Uses embedded ELF header (encoded as octal in printf)
// - macOS x86-64: Uses dd command to copy Mach-O header backward
// - macOS ARM64: Uses embedded ELF header (with APE loader)

const (
	// APE header must be page-aligned for ELF loading
	// Using 64KB for Windows allocation granularity compatibility
	apeHeaderSize = 65536

	// Page sizes
	pageSize4K  = 4096
	pageSize16K = 16384

	// ELF constants
	elfMagic      = "\x7fELF"
	elfClass64    = 2
	elfDataLSB    = 1
	elfOSABIFreeBSD = 9 // Use FreeBSD ABI per spec
	elfTypeExec   = 2
	elfMachineAMD64 = 0x3E
	elfMachineARM64 = 0xB7

	// Mach-O constants
	machoMagic64     = 0xFEEDFACF
	machoCPUTypeX64  = 0x01000007
	machoCPUSubtypeX64 = 0x80000003
	machoFileTypeExec = 0x2
	machoFlagNoUndefs = 0x1
	machoFlagSplitSegs = 0x200
	machoFlagPIE      = 0x200000

	// Load commands
	machoLCSegment64   = 0x19
	machoLCUUID        = 0x1b
	machoLCUnixThread  = 0x5
	machoLCMain        = 0x80000028

	// Segment protection
	machoProtRead    = 0x1
	machoProtWrite   = 0x2
	machoProtExec    = 0x4
)

// findAPEM1Loader looks for the macOS ARM64 APE loader (ape-m1.gz).
// Search order:
// 1. pkg/tool/darwin_arm64/ape-m1.gz (created by make.bash on Darwin)
// 2. src/gosmopolitan/pkg/tool/darwin_arm64/ape-m1.gz
// 3. ape/gosmopolitan/pkg/tool/darwin_arm64/ape-m1.gz
// 4. ape/ape-m1.gz (committed fallback for cross-compilation)
func findAPEM1Loader() []byte {
	goroot := runtime.GOROOT()
	if goroot == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(goroot, "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "ape-m1.gz"),
		filepath.Join(goroot, "src", "gosmopolitan", "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "ape-m1.gz"),
		filepath.Join(goroot, "ape", "gosmopolitan", "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "ape-m1.gz"),
		filepath.Join(goroot, "ape", "ape-m1.gz"),
	}
	for _, loaderPath := range candidates {
		data, err := os.ReadFile(loaderPath)
		if err == nil {
			return data
		}
	}
	return nil
}

// findAPEX86_64Loader looks for the macOS x86_64 APE loader (ape-x86_64.gz).
// Search order:
// 1. pkg/tool/darwin_amd64/ape-x86_64.gz (created by make.bash on Darwin)
// 2. src/gosmopolitan/pkg/tool/darwin_amd64/ape-x86_64.gz
// 3. ape/gosmopolitan/pkg/tool/darwin_amd64/ape-x86_64.gz
// 4. ape/ape-x86_64.gz (committed fallback for cross-compilation)
func findAPEX86_64Loader() []byte {
	goroot := runtime.GOROOT()
	if goroot == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(goroot, "pkg", "tool", "darwin_amd64", "ape-x86_64.gz"),
		filepath.Join(goroot, "src", "gosmopolitan", "pkg", "tool", "darwin_amd64", "ape-x86_64.gz"),
		filepath.Join(goroot, "ape", "gosmopolitan", "pkg", "tool", "darwin_amd64", "ape-x86_64.gz"),
		filepath.Join(goroot, "ape", "ape-x86_64.gz"),
	}
	for _, loaderPath := range candidates {
		data, err := os.ReadFile(loaderPath)
		if err == nil {
			return data
		}
	}
	return nil
}

// emitDynRela scans non-executable PT_LOAD segments for absolute pointers and
// generates R_X86_64_RELATIVE entries in .rela.dyn. This covers absolute
// addresses baked into Go metadata tables that must be rebased when Darwin
// loads the ET_DYN image at a randomized address.
//
// The output is laid out so a single new PT_LOAD carries both the .rela.dyn
// table and the dynamic entry vector, and the new PT_DYNAMIC points into
// that same PT_LOAD. The previous implementation put the new PT_DYNAMIC on a
// page not covered by any PT_LOAD, which made the APE loader fall off the
// end of mapped memory on darwin/amd64.
//
// Executable PT_LOAD segments are excluded because text may contain immediates
// that merely look like absolute pointers, and rewriting code slots is not
// safe. Read-only data segments are included because Go stores many metadata
// pointers there (including function-entry pointers used during runtime
// bootstrap), and those must be relocated just like writable data.
//
// Returns the modified elfData with PT_DYNAMIC + .rela.dyn added.
func emitDynRela(elfData []byte, apeHeaderSize uint64) []byte {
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
		pfW         = 2
		pfRW        = 6
		pageSize    = uint64(4096)
	)

	ePhoff := binary.LittleEndian.Uint64(elfData[32:40])
	ePhnum := binary.LittleEndian.Uint16(elfData[56:58])
	ePhentsize := int(binary.LittleEndian.Uint16(elfData[54:56]))
	virtmin := uint64(^uint64(0))
	virtmax := uint64(0)
	fileMax := uint64(0)

	type segment struct {
		vaddr, memsz, offset, filesz uint64
		flags                        uint32
	}
	var segs []segment

	for i := 0; i < int(ePhnum); i++ {
		off := int(ePhoff) + i*ePhentsize
		pType := binary.LittleEndian.Uint32(elfData[off:])
		if pType != ptLoad {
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
		if pOffset+pFilesz > fileMax {
			fileMax = pOffset + pFilesz
		}
	}
	if virtmin >= virtmax {
		return elfData
	}

	// Collect existing .rela.dyn offsets to avoid double-relocation.
	// We validate the PT_DYNAMIC content before using it: if the .dynamic
	// section contains garbage (e.g., uninitialized data from a linker bug),
	// we skip it entirely rather than risk poisoning existingRelocs with
	// fake r_offset values that would prevent emitDynRela from generating
	// the relocations we need.
	existingRelocs := make(map[uint64]bool)
	for i := 0; i < int(ePhnum); i++ {
		off := int(ePhoff) + i*ePhentsize
		if binary.LittleEndian.Uint32(elfData[off:]) != ptDynamic {
			continue
		}
		dynVaddr := binary.LittleEndian.Uint64(elfData[off+16:])
		dynFilesz := binary.LittleEndian.Uint64(elfData[off+32:])
		if dynFilesz < dynEnt {
			continue
		}
		for _, s := range segs {
			if s.vaddr <= dynVaddr && dynVaddr < s.vaddr+s.memsz {
				dynFileOff := int(s.offset) + int(dynVaddr-s.vaddr)
				if dynFileOff+int(dynFilesz) > len(elfData) {
					break
				}
				// Validate that the .dynamic section contains at least
				// one recognized DT_* tag before trusting its contents.
				// Garbage sections will have random d_tag values that
				// don't match any known constant.
				validDyn := false
				for j := uint64(0); j+dynEnt <= dynFilesz; j += dynEnt {
					dTag := int64(binary.LittleEndian.Uint64(elfData[dynFileOff+int(j):]))
					if dTag == dynTagNull || dTag == dynTagRela || dTag == dynTagRelaS ||
						dTag == dynTagRelaE || dTag == 1 /* DT_NEEDED */ || dTag == 5 /* DT_STRTAB */ ||
						dTag == 6 /* DT_SYMTAB */ || dTag == 10 /* DT_STRSZ */ || dTag == 11 /* DT_SYMENT */ ||
						dTag == 23 /* DT_RELACOUNT */ || dTag == 24 /* DT_PLTGOT */ {
						validDyn = true
						break
					}
				}
				if !validDyn {
					break
				}
				relaVaddr := uint64(0)
				relaSize := uint64(0)
				for j := uint64(0); j+dynEnt <= dynFilesz; j += dynEnt {
					dTag := int64(binary.LittleEndian.Uint64(elfData[dynFileOff+int(j):]))
					dVal := binary.LittleEndian.Uint64(elfData[dynFileOff+int(j)+8:])
					if dTag == dynTagNull {
						break
					}
					if dTag == dynTagRela {
						relaVaddr = dVal
					}
					if dTag == dynTagRelaS {
						relaSize = dVal
					}
				}
				if relaVaddr != 0 && relaSize != 0 &&
					relaSize%relaEnt == 0 && relaSize < 1<<30 {
					for _, s2 := range segs {
						if s2.vaddr <= relaVaddr && relaVaddr < s2.vaddr+s2.memsz {
							relaFileOff := int(s2.offset) + int(relaVaddr-s2.vaddr)
							if relaFileOff+int(relaSize) > len(elfData) {
								break
							}
							for k := uint64(0); k+relaEnt <= relaSize; k += relaEnt {
								rOff := binary.LittleEndian.Uint64(elfData[relaFileOff+int(k):])
								rInfo := binary.LittleEndian.Uint64(elfData[relaFileOff+int(k)+8:])
								if (rInfo & 0xffffffff) == 8 { // R_X86_64_RELATIVE only
									existingRelocs[rOff] = true
									// DEBUG: log first few
									if len(existingRelocs) <= 200 {
										f2, _ := os.OpenFile("/tmp/emitDynRela_exist", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
										fmt.Fprintf(f2, "existingRelocs[0x%x]=true (rInfo=0x%x)\n", rOff, rInfo)
										f2.Close()
									}
								}
							}
							break
						}
					}
				}
				break
			}
		}
	}

	// Scan non-executable PT_LOAD segments for absolute pointers.
	type relocEntry struct {
		offset, addend uint64
	}
	var entries []relocEntry
	// DEBUG: check specific pointer
	if len(elfData) > 0x1acf60 {
		dbgVal := binary.LittleEndian.Uint64(elfData[0x1acf58:])
		_ = os.WriteFile("/tmp/emitDynRela_dbg", []byte(fmt.Sprintf("val_at_1acf58=0x%x\n", dbgVal)), 0644)
	}
	for _, s := range segs {
		if s.flags&pfR == 0 || s.flags&pfX != 0 {
			continue
		}
		// DEBUG
		f, _ := os.OpenFile("/tmp/emitDynRela_allsegs", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		fmt.Fprintf(f, "seg: vaddr=0x%x offset=0x%x filesz=%d memsz=%d flags=%d\n", s.vaddr, s.offset, s.filesz, s.memsz, s.flags)
		f.Close()
		for j := uint64(0); j+8 <= s.filesz; j += 8 {
			fileOff := int(s.offset) + int(j)
			if fileOff+8 > len(elfData) {
				continue
			}
			val := binary.LittleEndian.Uint64(elfData[fileOff:])
			vaddr := s.vaddr + j
			if fileOff == 0x1acf58 {
				_ = os.WriteFile("/tmp/emitDynRela_hit", []byte(fmt.Sprintf("at offset 0x%x val=0x%x vaddr=0x%x existing=%v\n", fileOff, val, vaddr, existingRelocs[vaddr])), 0644)
			}
			if val >= virtmin && val < virtmax && !existingRelocs[vaddr] {
				entries = append(entries, relocEntry{vaddr, val})
			}
		}
	}
	if len(entries) == 0 {
		return elfData
	}

	// Build .rela.dyn: R_X86_64_RELATIVE entries (r_offset, r_info, r_addend).
	relaBuf := make([]byte, 0, len(entries)*relaEnt)
	for _, e := range entries {
		relaBuf = binary.LittleEndian.AppendUint64(relaBuf, e.offset)
		relaBuf = binary.LittleEndian.AppendUint64(relaBuf, 8) // R_X86_64_RELATIVE
		relaBuf = binary.LittleEndian.AppendUint64(relaBuf, e.addend)
	}
	relaLen := uint64(len(relaBuf))

	// Place the dynamic vector (DT_RELA, DT_RELASZ, DT_RELAENT, DT_NULL)
	// immediately after .rela.dyn so a single PT_LOAD covers both tables.
	dynEntTotal := uint64(4) * dynEnt

	segSize := relaLen + dynEntTotal
	segSizeAligned := (segSize + pageSize - 1) &^ (pageSize - 1)

	// Anchor the new PT_LOAD right after the highest existing segment
	// (virtual) and the actual end of the ELF file data, then page-align
	// both ends so the loader can mmap them independently.
	// Use len(elfData) instead of fileMax because the ELF file may contain
	// data beyond the last PT_LOAD segment (e.g., section headers, debug info).
	segFileOffset := (uint64(len(elfData)) + pageSize - 1) &^ (pageSize - 1)
	segVaddr := (virtmax + pageSize - 1) &^ (pageSize - 1)

	relaVaddr := segVaddr
	dynVaddr := segVaddr + relaLen

	// Build the output: original ELF + padding + new segment bytes.
	segTotal := segSizeAligned + (segFileOffset - uint64(len(elfData)))
	newData := make([]byte, 0, int(segFileOffset)+int(segTotal))
	newData = append(newData, elfData...)
	for uint64(len(newData)) < segFileOffset {
		newData = append(newData, 0)
	}

	// Append .rela.dyn entries.
	newData = append(newData, relaBuf...)

	// DEBUG: dump first relocation entry
	if len(relaBuf) >= 24 {
		_ = os.WriteFile("/tmp/emitDynRela_rela0", relaBuf[:24], 0644)
	}
	_ = os.WriteFile("/tmp/emitDynRela_info", []byte(fmt.Sprintf("segFileOffset=0x%x segVaddr=0x%x relaLen=%d dynEnt=%d newDataLen=%d relaBufLen=%d\n", segFileOffset, segVaddr, relaLen, len(relaBuf)/relaEnt, len(newData), len(relaBuf))), 0644)

	// Append the dynamic vector (DT_RELA, DT_RELASZ, DT_RELAENT, DT_NULL).
	writeDyn := func(tag, val uint64) {
		newData = binary.LittleEndian.AppendUint64(newData, tag)
		newData = binary.LittleEndian.AppendUint64(newData, val)
	}
	writeDyn(dynTagRela, relaVaddr)
	writeDyn(dynTagRelaS, relaLen)
	writeDyn(dynTagRelaE, relaEnt)
	writeDyn(dynTagNull, 0)

	// Pad the new segment to a page boundary.
	for uint64(len(newData)) < segFileOffset+segSizeAligned {
		newData = append(newData, 0)
	}

	// Disable the existing PT_DYNAMIC by switching it to PT_NULL. Our
	// replacement comes right after, so the loader picks it up.
	for i := 0; i < int(ePhnum); i++ {
		off := int(ePhoff) + i*ePhentsize
		if binary.LittleEndian.Uint32(newData[off:]) == ptDynamic {
			binary.LittleEndian.PutUint32(newData[off:], ptNull)
			break
		}
	}

	// Build the new PT_LOAD + PT_DYNAMIC headers.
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

	// We need two more phdr slots. The original ELF reserves some slack
	// after the existing program headers (the linker leaves headroom for
	// the PT_LOAD program header of the binary itself), but to be safe we
	// also grow the file if the next-phdr slot would overflow.
	insertPos := int(ePhoff) + int(ePhnum)*ePhentsize
	needed := insertPos + 2*ePhentsize
	if needed > len(newData) {
		grow := needed - len(newData)
		newData = append(newData, make([]byte, grow)...)
	}
	copy(newData[insertPos:], loadPhdr)
	copy(newData[insertPos+ePhentsize:], dynPhdr)

	// Update ELF header: e_phnum += 2
	binary.LittleEndian.PutUint16(newData[56:58], ePhnum+2)

	return newData
}
func (ctxt *Link) convertToAPE() {
	if ctxt.HeadType != objabi.Hcosmo {
		return
	}

	outfile := *flagOutfile
	if outfile == "" {
		return
	}

	// Read the ELF file we just created
	elfData, err := os.ReadFile(outfile)
	if err != nil {
		Exitf("cannot read output file for APE conversion: %v", err)
	}

	// Verify it's a valid ELF
	if len(elfData) < 64 || string(elfData[0:4]) != elfMagic {
		Exitf("output file is not a valid ELF binary")
	}

	// Emit .rela.dyn for absolute pointers not covered by existing relocations
	elfData = emitDynRela(elfData, uint64(apeHeaderSize))

	// Get ELF program headers
	elfPhoff := binary.LittleEndian.Uint64(elfData[32:40])
	elfPhnum := binary.LittleEndian.Uint16(elfData[56:58])
	phentsize := int(binary.LittleEndian.Uint16(elfData[54:56]))

	// PT_INTERP and PT_DYNAMIC are allowed (APE loader handles them for PIE)
	phdrBase := int(elfPhoff)

	// Get ELF entry point for the embedded header
	elfEntry := binary.LittleEndian.Uint64(elfData[24:32])

	// DEBUG: print program headers before adjustment
	for i := 0; i < int(elfPhnum); i++ {
		phoff := phdrBase + i*phentsize
		pType := binary.LittleEndian.Uint32(elfData[phoff : phoff+4])
		pFlags := binary.LittleEndian.Uint32(elfData[phoff+4 : phoff+8])
		pOffset := binary.LittleEndian.Uint64(elfData[phoff+8 : phoff+16])
		pVaddr := binary.LittleEndian.Uint64(elfData[phoff+16 : phoff+24])
		pFilesz := binary.LittleEndian.Uint64(elfData[phoff+32 : phoff+40])
		fmt.Fprintf(os.Stderr, "DEBUG pre-adj PH[%d]: type=%d flags=%d offset=0x%x vaddr=0x%x filesz=0x%x\n", i, pType, pFlags, pOffset, pVaddr, pFilesz)
	}

	// Try to load the pre-signed macOS loader.
	// ARM64: ape-m1.gz (pre-signed, for Apple Silicon)
	// x86_64: ape-x86_64.gz (APE loader for Intel Macs)
	var loaderData []byte
	if ctxt.Arch.Family == sys.ARM64 {
		loaderData = findAPEM1Loader()
	} else if ctxt.Arch.Family == sys.AMD64 {
		loaderData = findAPEX86_64Loader()
	}

	// Create the APE file
	apeFile, err := os.Create(outfile)
	if err != nil {
		Exitf("cannot create APE output: %v", err)
	}
	defer apeFile.Close()

	// Build the APE header with embedded formats
	header := makeAPEHeader(elfData, elfEntry, elfPhoff, elfPhnum, ctxt.Arch.Family, loaderData)

	if _, err := apeFile.Write(header); err != nil {
		Exitf("cannot write APE header: %v", err)
	}

	// Patch p_offset values in the ELF payload.
	// The APE format prepends apeHeaderSize bytes before the ELF data,
	// so the APE loader (which reads p_offset as file-absolute) needs
	// p_offset += apeHeaderSize for any segment whose p_offset is
	// consumed directly by the loader. We adjust both PT_LOAD and the
	// replacement PT_DYNAMIC, so the dynamic table stays inside the
	// mapped region produced by emitDynRela.
	for i := 0; i < int(elfPhnum); i++ {
		phoff := phdrBase + i*phentsize
		pType := binary.LittleEndian.Uint32(elfData[phoff : phoff+4])
		if pType != 1 && pType != 2 { // PT_LOAD or PT_DYNAMIC
			continue
		}
		offField := phoff + 8 // p_offset field
		old := binary.LittleEndian.Uint64(elfData[offField : offField+8])
		binary.LittleEndian.PutUint64(elfData[offField:offField+8], old+uint64(apeHeaderSize))
	}

	// DEBUG: print program headers after adjustment
	for i := 0; i < int(elfPhnum); i++ {
		phoff := phdrBase + i*phentsize
		pType := binary.LittleEndian.Uint32(elfData[phoff : phoff+4])
		pOffset := binary.LittleEndian.Uint64(elfData[phoff+8 : phoff+16])
		fmt.Fprintf(os.Stderr, "DEBUG post-adj PH[%d]: type=%d offset=0x%x\n", i, pType, pOffset)
	}

	// Write the ELF payload at the expected offset
	if _, err := apeFile.Write(elfData); err != nil {
		Exitf("cannot write ELF payload: %v", err)
	}

	// Make executable
	if err := os.Chmod(outfile, 0755); err != nil {
		Exitf("cannot chmod APE output: %v", err)
	}
}

// makeAPEHeader creates an APE header following the specification.
// The header is a polyglot containing:
// - MZ/PE header for Windows
// - Shell script with printf-encoded ELF header for Linux/BSD
// - Mach-O header and dd command for macOS x86-64
// - Pre-signed Mach-O loader for macOS ARM64 (optional)
func makeAPEHeader(elfData []byte, elfEntry, elfPhoff uint64, elfPhnum uint16, arch sys.ArchFamily, loaderData []byte) []byte {
	header := make([]byte, apeHeaderSize)
	loaderCacheName := ".ape-go"
	if len(loaderData) > 0 {
		sum := sha256.Sum256(loaderData)
		loaderCacheName = fmt.Sprintf(".ape-go-%x", sum[:8])
	}

	// Determine page size based on architecture
	pageSize := uint64(pageSize4K)
	if arch == sys.ARM64 {
		pageSize = pageSize16K
	}

	// ELF payload starts after the APE header
	elfOffset := uint64(apeHeaderSize)

	// Entry point (used for Mach-O header on x86-64)
	apeEntry := elfEntry

	// Create the modified ELF header that points into the APE file
	// This header will be encoded as octal in a printf statement
	embeddedElf := makeEmbeddedElfHeader(elfData, elfOffset, pageSize, arch)

	// The current apple-silicon APE loader reads e_phoff from the embedded
	// ELF header and then preads the program headers from the APE file at that
	// absolute offset. Keep e_phoff pointing at the real program headers in the
	// ELF payload instead of rewriting it to an in-memory offset.
	embeddedElfWithPhdrs := embeddedElf

	// Create Mach-O header for macOS x86-64 (fallback when no loader is available)
	// Skip if loader is available to avoid overlapping with loader data.
	var machoHeader []byte
	var machoOffset, machoSize int
	if arch == sys.AMD64 && len(loaderData) == 0 {
		machoHeader = makeMachoHeader(elfData, elfOffset, apeEntry)
		machoOffset = 0x1000 // 4KB into the header
		machoSize = len(machoHeader)
	}

	// === Build the APE header with shell script ===
	//
	// The APE format is a polyglot that must satisfy:
	// 1. DOS/PE: Starts with "MZ", e_lfanew at 0x3C points to PE header at 0x80
	// 2. Shell: Valid shell script that can run on UNIX systems
	//
	// Structure:
	// - Bytes 0-7: "MZqFpD='" - DOS magic + shell variable start
	// - Byte 8: newline (required by spec for shell safety)
	// - Bytes 9-59: Filler (inside shell single quote)
	// - Bytes 60-63 (0x3C): e_lfanew = 0x80 (binary, inside quote)
	// - Bytes 64-127: More filler until we close the quote
	// - After PE header area: Close quote and actual script
	//
	// The shell script is placed after offset 0x200 to avoid PE header conflicts

	// Write the APE magic at offset 0
	copy(header[0:8], []byte("MZqFpD='"))
	header[8] = '\n'

	// Fill bytes 9-59 with safe characters (inside the single-quoted string)
	// These will be part of the shell variable value (ignored)
	for i := 9; i < 0x3C; i++ {
		header[i] = ' '
	}

	// e_lfanew at 0x3C-0x3F - must point to PE header at 0x80
	// This binary data is inside the single-quoted string (safe)
	binary.LittleEndian.PutUint32(header[0x3C:], 0x80)

	// Fill bytes 0x40-0x7F with spaces (still in quoted string)
	for i := 0x40; i < 0x80; i++ {
		header[i] = ' '
	}

	// PE header goes at 0x80 - this is binary data
	// We need to close the quote before this and use a here-doc to absorb it
	// Rewrite bytes just before 0x80 to close quote and start here-doc

	// At byte 0x40, close the quote and start a here-doc to absorb PE header
	heredocStart := []byte("'\n: <<'__APE__'\n")
	copy(header[0x40:], heredocStart)

	// The PE header at 0x80 will be absorbed by the here-doc
	// We need to place the here-doc terminator and script after the PE header area

	// The script starts at offset 0x400 (after PE code section)
	// Build the script content
	var script bytes.Buffer

	// Here-doc terminator and printf with embedded ELF header
	script.WriteString("__APE__\n")

	// Printf statement for the embedded ELF header (per spec)
	// The printf must exist for APE interpreters to parse, but we redirect
	// stdout to /dev/null when running as a shell script to avoid garbage output
	// Always use fixed-width \NNN octal encoding so the encoded size is constant.
	// We encode embeddedElfWithPhdrs (ELF header + adjusted program headers).
	// The loader parses them from a memory buffer, with e_phoff=64 pointing
	// to the program headers right after the ELF header.
	script.WriteString("printf '")
	for _, b := range embeddedElfWithPhdrs {
		fmt.Fprintf(&script, "\\%03o", b)
	}
	script.WriteString("' >/dev/null 2>&1\n")

	// Add the main execution logic
	script.WriteString(`o="$0"
[ -x "$o" ] || o=$(command -v "$0" 2>/dev/null) || o="$0"
case "$o" in /*) ;; *) o="$(cd "$(dirname "$o")" 2>/dev/null && echo "$(pwd)/$(basename "$o")")" || o="./$o" ;; esac
case "$(uname -s)" in
Linux*)
  t="${TMPDIR:-/tmp}/.ape.$$.$(id -u)"
  trap 'rm -f "$t"' EXIT
`)
	fmt.Fprintf(&script, "  tail -c +%d \"$o\" > \"$t\"\n", elfOffset+1)
	script.WriteString(`  chmod +x "$t"
  exec "$t" "$@"
  ;;
Darwin*)
  case "$(uname -m)" in
  x86_64)
`)
	if arch == sys.AMD64 && len(loaderData) > 0 {
		// Embedded x86_64 loader: extract, cache, and exec.
		fmt.Fprintf(&script, "    t=\"${TMPDIR:-${HOME:-.}}/%s\"\n", loaderCacheName)
		script.WriteString(`    [ -x "$t" ] && exec "$t" "$o" "$@"
`)
		fmt.Fprintf(&script, "    dd if=\"$o\" bs=1 skip=LOADER_OFFSET count=%d 2>/dev/null | gzip -dc >\"$t.$$\" || exit\n", len(loaderData))
		script.WriteString(`    chmod 755 "$t.$$" || exit
    mv -f "$t.$$" "$t" || exit
    exec "$t" "$o" "$@"
`)
	} else if arch == sys.AMD64 && machoSize > 0 {
		bs := 8
		skip := machoOffset / bs
		count := (machoSize + bs - 1) / bs
		fmt.Fprintf(&script, "    dd if=\"$o\" of=\"$o\" bs=%d skip=%d count=%d conv=notrunc 2>/dev/null\n", bs, skip, count)
		script.WriteString("    exec \"$o\" \"$@\"\n")
	} else {
		script.WriteString("    echo 'APE: macOS x86_64 requires amd64 binary' >&2; exit 1\n")
	}
	script.WriteString(`    ;;
  arm64)
`)
	if arch == sys.ARM64 && len(loaderData) > 0 {
		// Pre-signed loader embedded: extract, cache, and exec.
		fmt.Fprintf(&script, "    t=\"${TMPDIR:-${HOME:-.}}/%s\"\n", loaderCacheName)
		script.WriteString(`    [ -x "$t" ] && exec "$t" "$o" "$@"
`)
		// We'll fill in the dd offset and count after we know where the loader is placed.
		// Use placeholders for now.
		fmt.Fprintf(&script, "    dd if=\"$o\" bs=1 skip=LOADER_OFFSET count=%d 2>/dev/null | gzip -dc >\"$t.$$\" || exit\n", len(loaderData))
		script.WriteString(`    chmod 755 "$t.$$" || exit
    mv -f "$t.$$" "$t" || exit
    exec "$t" "$o" "$@"
`)
	} else {
		script.WriteString(`    echo 'APE: Install APE loader: https://justine.lol/ape.html' >&2
    exit 1
`)
	}
	script.WriteString(`    ;;
  esac
  ;;
FreeBSD*|OpenBSD*|NetBSD*)
  t="${TMPDIR:-/tmp}/.ape.$$.$(id -u)"
  trap 'rm -f "$t"' EXIT
`)
	fmt.Fprintf(&script, "  tail -c +%d \"$o\" > \"$t\"\n", elfOffset+1)
	script.WriteString(`  chmod +x "$t"
  exec "$t" "$@"
  ;;
esac
exit 1
`)

	scriptBytes := script.Bytes()

	// Place script at offset 0x400
	scriptOffset := 0x400
	if len(scriptBytes) > apeHeaderSize-scriptOffset {
		Exitf("APE shell script too large: %d bytes", len(scriptBytes))
	}
	copy(header[scriptOffset:], scriptBytes)

	// Place the compressed loader right after the script
	loaderOffset := 0
	if len(loaderData) > 0 {
		loaderOffset = scriptOffset + len(scriptBytes)
		// Align to 8 bytes
		loaderOffset = (loaderOffset + 7) &^ 7
		if loaderOffset+len(loaderData) > apeHeaderSize {
			Exitf("APE loader too large to fit in header: %d bytes", len(loaderData))
		}
		copy(header[loaderOffset:], loaderData)

		// Replace the LOADER_OFFSET placeholder in the script
		placeholder := []byte("LOADER_OFFSET")
		offsetStr := []byte(fmt.Sprintf("%d", loaderOffset))
		// Find and replace all occurrences in the header (script is already copied there)
		for i := scriptOffset; i < scriptOffset+len(scriptBytes)-len(placeholder); i++ {
			if bytes.Equal(header[i:i+len(placeholder)], placeholder) {
				// Replace with the actual offset (pad with spaces to maintain script length)
				copy(header[i:], offsetStr)
				for j := len(offsetStr); j < len(placeholder); j++ {
					header[i+j] = ' '
				}
			}
		}
	}

	// Re-encode the embedded ELF header into the header buffer.
	// The printf statement is at a known fixed offset.
	// Layout: "__APE__\n" (8) + "printf '" (8) = 16 bytes before data.
	printfDataOffset := scriptOffset + 16
	for i, b := range embeddedElfWithPhdrs {
		off := printfDataOffset + i*4
		header[off] = '\\'
		header[off+1] = '0' + byte(b>>6)
		header[off+2] = '0' + byte((b>>3)&7)
		header[off+3] = '0' + byte(b&7)
	}

	// === PE Header at offset 0x80 ===
	// Required for Windows support
	writePEHeader(header, arch)

	// === Mach-O header for macOS x86-64 ===
	if machoSize > 0 && machoOffset+machoSize <= apeHeaderSize {
		copy(header[machoOffset:], machoHeader)
	}

	// Ensure there's a newline before the script (required for heredoc terminator)
	// The __APE__ at the start of the script must be at the beginning of a line
	if scriptOffset > 0 {
		header[scriptOffset-1] = '\n'
	}

	// Pad remainder with newlines (safe for shell parsing)
	// Start after the script ends, but skip the loader area if present
	// IMPORTANT: Must NOT corrupt the PE header (0x80) or Mach-O header regions.
	scriptEnd := scriptOffset + len(scriptBytes)
	padEnd := apeHeaderSize
	if loaderOffset > 0 && loaderOffset+len(loaderData) > scriptEnd {
		padEnd = loaderOffset
	}
	for i := scriptEnd; i < padEnd; i++ {
		// Skip Mach-O header region
		if machoSize > 0 && i >= machoOffset && i < machoOffset+machoSize {
			continue
		}
		if header[i] == 0 {
			header[i] = '\n'
		}
	}
	// Pad after the loader with newlines (but skip Mach-O header region)
	if loaderOffset > 0 {
		loaderEnd := loaderOffset + len(loaderData)
		for i := loaderEnd; i < apeHeaderSize; i++ {
			// Skip Mach-O header region
			if machoSize > 0 && i >= machoOffset && i < machoOffset+machoSize {
				continue
			}
			if header[i] == 0 {
				header[i] = '\n'
			}
		}
	}

	return header
}

// makeEmbeddedElfHeader creates an ELF header for embedding in the APE printf statement.
// This header points to the actual ELF segments in the APE file.
func makeEmbeddedElfHeader(origElf []byte, elfOffset uint64, pageSize uint64, arch sys.ArchFamily) []byte {
	// Create a minimal ELF header (64 bytes for ELF64)
	hdr := make([]byte, 64)

	// ELF magic
	copy(hdr[0:4], elfMagic)
	hdr[4] = elfClass64                    // 64-bit
	hdr[5] = elfDataLSB                    // Little endian
	hdr[6] = 1                             // ELF version
	hdr[7] = elfOSABIFreeBSD               // FreeBSD ABI per spec

	// Object file type - copy from original ELF (ET_EXEC or ET_DYN)
	binary.LittleEndian.PutUint16(hdr[16:], binary.LittleEndian.Uint16(origElf[16:18]))

	// Machine type
	switch arch {
	case sys.ARM64:
		binary.LittleEndian.PutUint16(hdr[18:], elfMachineARM64)
	default:
		binary.LittleEndian.PutUint16(hdr[18:], elfMachineAMD64)
	}

	// ELF version
	binary.LittleEndian.PutUint32(hdr[20:], 1)

	// Entry point - copy from original
	copy(hdr[24:32], origElf[24:32])

	// Program header offset - adjusted for APE header
	phoff := binary.LittleEndian.Uint64(origElf[32:40])
	binary.LittleEndian.PutUint64(hdr[32:], phoff+elfOffset)

	// Section header offset (set to 0, not used for execution)
	binary.LittleEndian.PutUint64(hdr[40:], 0)

	// Flags
	binary.LittleEndian.PutUint32(hdr[48:], 0)

	// ELF header size
	binary.LittleEndian.PutUint16(hdr[52:], 64)

	// Program header entry size and count - copy from original
	copy(hdr[54:56], origElf[54:56]) // e_phentsize
	copy(hdr[56:58], origElf[56:58]) // e_phnum

	// Section header entry size and count (not used)
	binary.LittleEndian.PutUint16(hdr[58:], 64)
	binary.LittleEndian.PutUint16(hdr[60:], 0)
	binary.LittleEndian.PutUint16(hdr[62:], 0)

	return hdr
}

// makeMachoHeader creates a Mach-O header for macOS x86-64.
// It reads the ELF's PT_LOAD segments to determine the correct virtual addresses.
func makeMachoHeader(elfData []byte, elfOffset uint64, entry uint64) []byte {
	var buf bytes.Buffer
	type loadSegment struct {
		name     string
		vmaddr   uint64
		vmsize   uint64
		fileoff  uint64
		filesize uint64
		prot     uint32
	}

	var loads []loadSegment
	if len(elfData) >= 64 {
		elfPhoff := binary.LittleEndian.Uint64(elfData[32:40])
		elfPhnum := binary.LittleEndian.Uint16(elfData[56:58])
		phentsize := int(binary.LittleEndian.Uint16(elfData[54:56]))
		segNames := []string{"__TEXT", "__RODATA", "__DATA"}
		for i := 0; i < int(elfPhnum); i++ {
			phoff := int(elfPhoff) + i*phentsize
			if phoff+56 > len(elfData) {
				break
			}
			pType := binary.LittleEndian.Uint32(elfData[phoff : phoff+4])
			if pType != 1 { // PT_LOAD
				continue
			}
			pFlags := binary.LittleEndian.Uint32(elfData[phoff+4 : phoff+8])
			pOffset := binary.LittleEndian.Uint64(elfData[phoff+8 : phoff+16])
			pVaddr := binary.LittleEndian.Uint64(elfData[phoff+16 : phoff+24])
			pFilesz := binary.LittleEndian.Uint64(elfData[phoff+32 : phoff+40])
			pMemsz := binary.LittleEndian.Uint64(elfData[phoff+40 : phoff+48])

			prot := uint32(0)
			if pFlags&4 != 0 {
				prot |= machoProtRead
			}
			if pFlags&2 != 0 {
				prot |= machoProtWrite
			}
			if pFlags&1 != 0 {
				prot |= machoProtExec
			}

			name := "__LOAD"
			if len(loads) < len(segNames) {
				name = segNames[len(loads)]
			}
			loads = append(loads, loadSegment{
				name:     name,
				vmaddr:   pVaddr,
				vmsize:   pMemsz,
				fileoff:  pOffset + elfOffset,
				filesize: pFilesz,
				prot:     prot,
			})
		}
	}
	if len(loads) == 0 {
		elfSize := uint64(len(elfData))
		loads = append(loads, loadSegment{
			name:     "__TEXT",
			vmaddr:   0x400000,
			vmsize:   elfSize,
			fileoff:  elfOffset,
			filesize: elfSize,
			prot:     machoProtRead | machoProtExec,
		})
	}

	// Mach-O header (32 bytes)
	binary.Write(&buf, binary.LittleEndian, uint32(machoMagic64))      // magic
	binary.Write(&buf, binary.LittleEndian, uint32(machoCPUTypeX64))   // cputype
	binary.Write(&buf, binary.LittleEndian, uint32(machoCPUSubtypeX64)) // cpusubtype
	binary.Write(&buf, binary.LittleEndian, uint32(machoFileTypeExec)) // filetype
	binary.Write(&buf, binary.LittleEndian, uint32(len(loads)+3))           // ncmds (__PAGEZERO + segments + LC_UUID + LC_UNIXTHREAD)
	binary.Write(&buf, binary.LittleEndian, uint32((len(loads)+1)*72+24+184)) // sizeofcmds
	binary.Write(&buf, binary.LittleEndian, uint32(machoFlagNoUndefs|machoFlagSplitSegs)) // flags
	binary.Write(&buf, binary.LittleEndian, uint32(0))                 // reserved

	// LC_SEGMENT_64 for __PAGEZERO. The upstream loader uses a 2MB guard region.
	binary.Write(&buf, binary.LittleEndian, uint32(machoLCSegment64))
	binary.Write(&buf, binary.LittleEndian, uint32(72))
	var pagezero [16]byte
	copy(pagezero[:], "__PAGEZERO")
	buf.Write(pagezero[:])
	binary.Write(&buf, binary.LittleEndian, uint64(0))
	binary.Write(&buf, binary.LittleEndian, uint64(0x200000))
	binary.Write(&buf, binary.LittleEndian, uint64(0))
	binary.Write(&buf, binary.LittleEndian, uint64(0))
	binary.Write(&buf, binary.LittleEndian, uint32(0))
	binary.Write(&buf, binary.LittleEndian, uint32(0))
	binary.Write(&buf, binary.LittleEndian, uint32(0))
	binary.Write(&buf, binary.LittleEndian, uint32(0))

	for _, seg := range loads {
		binary.Write(&buf, binary.LittleEndian, uint32(machoLCSegment64)) // cmd
		binary.Write(&buf, binary.LittleEndian, uint32(72))               // cmdsize
		var name [16]byte
		copy(name[:], seg.name)
		buf.Write(name[:])
		vmsize := seg.vmsize
		if vmsize < seg.filesize {
			vmsize = seg.filesize
		}
		binary.Write(&buf, binary.LittleEndian, seg.vmaddr)
		binary.Write(&buf, binary.LittleEndian, vmsize)
		binary.Write(&buf, binary.LittleEndian, seg.fileoff)
		binary.Write(&buf, binary.LittleEndian, seg.filesize)
		binary.Write(&buf, binary.LittleEndian, seg.prot)
		binary.Write(&buf, binary.LittleEndian, seg.prot)
		binary.Write(&buf, binary.LittleEndian, uint32(0))
		binary.Write(&buf, binary.LittleEndian, uint32(0))
	}

	// LC_UUID. Keep a fixed synthetic UUID like the existing loader stub.
	binary.Write(&buf, binary.LittleEndian, uint32(machoLCUUID))
	binary.Write(&buf, binary.LittleEndian, uint32(24))
	binary.Write(&buf, binary.LittleEndian, uint64(0x4527148ba7a513ef))
	binary.Write(&buf, binary.LittleEndian, uint64(0x56fa865940665e8f))

	// LC_UNIXTHREAD (184 bytes for x86_64)
	binary.Write(&buf, binary.LittleEndian, uint32(machoLCUnixThread)) // cmd
	binary.Write(&buf, binary.LittleEndian, uint32(184))              // cmdsize
	binary.Write(&buf, binary.LittleEndian, uint32(4))                // flavor (x86_THREAD_STATE64)
	binary.Write(&buf, binary.LittleEndian, uint32(42))               // count

	// Thread state (42 uint64 values = 336 bytes, but we only write key ones)
	// Registers: rax, rbx, rcx, rdx, rdi, rsi, rbp, rsp, r8-r15, rip, rflags, cs, fs, gs
	for i := 0; i < 16; i++ {
		binary.Write(&buf, binary.LittleEndian, uint64(0)) // rax through r15
	}
	binary.Write(&buf, binary.LittleEndian, entry)    // rip (entry point)
	binary.Write(&buf, binary.LittleEndian, uint64(0)) // rflags
	for i := 0; i < 4; i++ {
		binary.Write(&buf, binary.LittleEndian, uint64(0)) // cs, fs, gs, etc.
	}

	return buf.Bytes()
}

// writePEHeader writes the PE header for Windows support.
func writePEHeader(header []byte, arch sys.ArchFamily) {
	peStart := 0x80

	// PE Signature
	copy(header[peStart:], []byte{'P', 'E', 0, 0})

	// COFF Header
	coffStart := peStart + 4
	var machineType uint16
	switch arch {
	case sys.ARM64:
		machineType = 0xAA64
	default:
		machineType = 0x8664
	}
	binary.LittleEndian.PutUint16(header[coffStart+0:], machineType)
	binary.LittleEndian.PutUint16(header[coffStart+2:], 1)     // NumberOfSections
	binary.LittleEndian.PutUint32(header[coffStart+4:], 0)     // TimeDateStamp
	binary.LittleEndian.PutUint32(header[coffStart+8:], 0)     // PointerToSymbolTable
	binary.LittleEndian.PutUint32(header[coffStart+12:], 0)    // NumberOfSymbols
	binary.LittleEndian.PutUint16(header[coffStart+16:], 240)  // SizeOfOptionalHeader
	binary.LittleEndian.PutUint16(header[coffStart+18:], 0x22) // Characteristics

	// Optional Header (PE32+)
	optStart := coffStart + 20
	binary.LittleEndian.PutUint16(header[optStart+0:], 0x20B)       // Magic: PE32+
	header[optStart+2] = 1                                          // MajorLinkerVersion
	header[optStart+3] = 0                                          // MinorLinkerVersion
	binary.LittleEndian.PutUint32(header[optStart+4:], 0x200)       // SizeOfCode
	binary.LittleEndian.PutUint32(header[optStart+8:], 0)           // SizeOfInitializedData
	binary.LittleEndian.PutUint32(header[optStart+12:], 0)          // SizeOfUninitializedData
	binary.LittleEndian.PutUint32(header[optStart+16:], 0x1000)     // AddressOfEntryPoint
	binary.LittleEndian.PutUint32(header[optStart+20:], 0x1000)     // BaseOfCode
	binary.LittleEndian.PutUint64(header[optStart+24:], 0x140000000) // ImageBase
	binary.LittleEndian.PutUint32(header[optStart+32:], 0x1000)     // SectionAlignment
	binary.LittleEndian.PutUint32(header[optStart+36:], 0x200)      // FileAlignment
	binary.LittleEndian.PutUint16(header[optStart+40:], 6)          // MajorOSVersion
	binary.LittleEndian.PutUint16(header[optStart+42:], 0)          // MinorOSVersion
	binary.LittleEndian.PutUint16(header[optStart+44:], 0)          // MajorImageVersion
	binary.LittleEndian.PutUint16(header[optStart+46:], 0)          // MinorImageVersion
	binary.LittleEndian.PutUint16(header[optStart+48:], 6)          // MajorSubsystemVersion
	binary.LittleEndian.PutUint16(header[optStart+50:], 0)          // MinorSubsystemVersion
	binary.LittleEndian.PutUint32(header[optStart+52:], 0)          // Win32VersionValue
	binary.LittleEndian.PutUint32(header[optStart+56:], 0x2000)     // SizeOfImage
	binary.LittleEndian.PutUint32(header[optStart+60:], 0x200)      // SizeOfHeaders
	binary.LittleEndian.PutUint32(header[optStart+64:], 0)          // CheckSum
	binary.LittleEndian.PutUint16(header[optStart+68:], 3)          // Subsystem: CONSOLE
	binary.LittleEndian.PutUint16(header[optStart+70:], 0x8160)     // DllCharacteristics
	binary.LittleEndian.PutUint64(header[optStart+72:], 0x100000)   // SizeOfStackReserve
	binary.LittleEndian.PutUint64(header[optStart+80:], 0x1000)     // SizeOfStackCommit
	binary.LittleEndian.PutUint64(header[optStart+88:], 0x100000)   // SizeOfHeapReserve
	binary.LittleEndian.PutUint64(header[optStart+96:], 0x1000)     // SizeOfHeapCommit
	binary.LittleEndian.PutUint32(header[optStart+104:], 0)         // LoaderFlags
	binary.LittleEndian.PutUint32(header[optStart+108:], 16)        // NumberOfRvaAndSizes

	// Section Header
	sectStart := optStart + 240
	copy(header[sectStart:], []byte(".text\x00\x00\x00"))
	binary.LittleEndian.PutUint32(header[sectStart+8:], 0x1000)
	binary.LittleEndian.PutUint32(header[sectStart+12:], 0x1000)
	binary.LittleEndian.PutUint32(header[sectStart+16:], 0x200)
	binary.LittleEndian.PutUint32(header[sectStart+20:], 0x200)
	binary.LittleEndian.PutUint32(header[sectStart+24:], 0)
	binary.LittleEndian.PutUint32(header[sectStart+28:], 0)
	binary.LittleEndian.PutUint16(header[sectStart+32:], 0)
	binary.LittleEndian.PutUint16(header[sectStart+34:], 0)
	binary.LittleEndian.PutUint32(header[sectStart+36:], 0x60000020)

	// Minimal code at 0x200
	header[0x200] = 0x31 // xor eax, eax
	header[0x201] = 0xC0
	header[0x202] = 0xC3 // ret
}
