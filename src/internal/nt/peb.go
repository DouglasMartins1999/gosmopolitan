// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package nt

import (
	"internal/cosmo"
	"unsafe"
)

// Windows PEB (Process Environment Block) structures.
// These are stable across all Windows versions since NT 4.0.

// peb is the Process Environment Block, accessible via GS:[0x60].
type peb struct {
	Reserved1 [2]byte
	BeingDebugged byte
	Reserved2 [1]byte
	Reserved3 [2]uintptr
	Ldr       *pebLdrData
}

// pebLdrData is the PEB Loader Data.
type pebLdrData struct {
	Reserved1 [8]byte
	Reserved2 [3]uintptr
	InMemoryOrderModuleList listEntry
}

// listEntry is a doubly-linked list entry.
type listEntry struct {
	Flink *listEntry
	Blink *listEntry
}

// ldrDataTableEntry is a loader data table entry.
// The InMemoryOrderModuleList links are at offset 0,
// so the entry starts 2 pointers before the actual data.
type ldrDataTableEntry struct {
	InMemoryOrderLinks listEntry
	Reserved1          [2]uintptr
	DllBase            uintptr
	Reserved2          [2]uintptr
	FullDllName        unicodeString
	BaseDllName        unicodeString
}

// unicodeString is a Windows UNICODE_STRING.
type unicodeString struct {
	Length        uint16
	MaximumLength uint16
	Buffer        *uint16
}

// peHeader is the PE file header.
type peHeader struct {
	Signature uint32
	FileHeader peFileHeader
}

type peFileHeader struct {
	Machine              uint16
	NumberOfSections     uint16
	TimeDateStamp        uint32
	PointerToSymbolTable uint32
	NumberOfSymbols      uint32
	SizeOfOptionalHeader uint16
	Characteristics      uint16
}

// peOptionalHeader64 is the PE32+ optional header (partial).
type peOptionalHeader64 struct {
	Magic                       uint16
	MajorLinkerVersion          byte
	MinorLinkerVersion          byte
	SizeOfCode                  uint32
	SizeOfInitializedData       uint32
	SizeOfUninitializedData     uint32
	AddressOfEntryPoint         uint32
	BaseOfCode                  uint32
	ImageBase                   uint64
	SectionAlignment            uint32
	FileAlignment               uint32
	MajorOperatingSystemVersion uint16
	MinorOperatingSystemVersion uint16
	MajorImageVersion           uint16
	MinorImageVersion           uint16
	MajorSubsystemVersion       uint16
	MinorSubsystemVersion       uint16
	Win32VersionValue           uint32
	SizeOfImage                 uint32
	SizeOfHeaders               uint32
	CheckSum                    uint32
	Subsystem                   uint16
	DllCharacteristics          uint16
	SizeOfStackReserve          uint64
	SizeOfStackCommit           uint64
	SizeOfHeapReserve           uint64
	SizeOfHeapCommit            uint64
	LoaderFlags                 uint32
	NumberOfRvaAndSizes         uint32
}

// exportDirectory is the PE export directory table.
type exportDirectory struct {
	Characteristics       uint32
	TimeDateStamp         uint32
	MajorVersion          uint16
	MinorVersion          uint16
	Name                  uint32
	Base                  uint32
	NumberOfFunctions     uint32
	NumberOfNames         uint32
	AddressOfFunctions    uint32
	AddressOfNames        uint32
	AddressOfNameOrdinals uint32
}

// Resolved function pointers. Set by resolveWindowsAPIs() on Windows hosts.
var (
	loadlibraryAddr    uintptr
	freelibraryAddr    uintptr
	getprocaddressAddr uintptr
	getlasterrorAddr   uintptr
)

// resolveWindowsAPIs resolves Windows API function addresses by walking
// the Process Environment Block and parsing kernel32.dll's export table.
// This is called from init() only on Windows hosts.
func resolveWindowsAPIs() {
	if !cosmo.IsWindows() {
		return
	}

	// Find kernel32.dll base address via PEB.
	k32 := findKernel32()
	if k32 == 0 {
		return
	}

	// Parse export table to find function addresses.
	loadlibraryAddr = findExport(k32, "LoadLibraryA")
	freelibraryAddr = findExport(k32, "FreeLibrary")
	getprocaddressAddr = findExport(k32, "GetProcAddress")
	getlasterrorAddr = findExport(k32, "GetLastError")
}

// findKernel32 walks the PEB to find kernel32.dll's base address.
//
//go:nosplit
func findKernel32() uintptr {
	// GS:[0x60] = PEB pointer (Windows x64 TEB).
	pebPtr := *(*uintptr)(unsafe.Pointer(uintptr(0x60)))
	if pebPtr == 0 {
		return 0
	}

	p := (*peb)(unsafe.Pointer(pebPtr))
	if p.Ldr == nil {
		return 0
	}

	// Walk InMemoryOrderModuleList.
	// The list head is a sentinel; start from the first real entry.
	entry := p.Ldr.InMemoryOrderModuleList.Flink
	if entry == nil {
		return 0
	}

	for i := 0; i < 100; i++ { // safety limit
		mod := (*ldrDataTableEntry)(unsafe.Pointer(
			uintptr(unsafe.Pointer(entry)) - unsafe.Offsetof(ldrDataTableEntry{}.InMemoryOrderLinks),
		))

		if mod.DllBase != 0 && mod.BaseDllName.Buffer != nil {
			name := unicodeToString(mod.BaseDllName.Buffer, mod.BaseDllName.Length)
			if equalsIgnoreCase(name, "KERNEL32.DLL") {
				return mod.DllBase
			}
		}

		entry = entry.Flink
		if entry == nil || entry == p.Ldr.InMemoryOrderModuleList.Flink {
			break
		}
	}

	return 0
}

// findExport finds an exported function by name in a PE module.
//
//go:nosplit
func findExport(base uintptr, name string) uintptr {
	if base == 0 {
		return 0
	}

	// DOS header: e_lfanew at offset 0x3C.
	eLfanew := *(*int32)(unsafe.Pointer(base + 0x3C))
	peBase := base + uintptr(eLfanew)

	// PE signature check.
	if *(*uint32)(unsafe.Pointer(peBase)) != 0x00004550 { // "PE\0\0"
		return 0
	}

	// Optional header starts after the 24-byte file header.
	optBase := peBase + 24

	// Check PE32+ magic (0x20b).
	magic := *(*uint16)(unsafe.Pointer(optBase))
	if magic != 0x20b {
		return 0
	}

	// Export directory RVA is at offset 112 in PE32+ optional header.
	// (Data directory starts at offset 112: 16 fields * 8 bytes each)
	// But actually: NumberOfRvaAndSizes is at offset 108, then data dirs start at 112.
	exportRVA := *(*uint32)(unsafe.Pointer(optBase + 112))
	exportSize := *(*uint32)(unsafe.Pointer(optBase + 116))
	if exportRVA == 0 || exportSize == 0 {
		return 0
	}

	expDir := (*exportDirectory)(unsafe.Pointer(base + uintptr(exportRVA)))

	// Walk the export name table to find our function.
	names := unsafe.Slice((*uint32)(unsafe.Pointer(base+uintptr(expDir.AddressOfNames))), expDir.NumberOfNames)
	ordinals := unsafe.Slice((*uint16)(unsafe.Pointer(base+uintptr(expDir.AddressOfNameOrdinals))), expDir.NumberOfNames)
	functions := unsafe.Slice((*uint32)(unsafe.Pointer(base+uintptr(expDir.AddressOfFunctions))), expDir.NumberOfFunctions)

	for i := uint32(0); i < expDir.NumberOfNames; i++ {
		funcName := cStringAt(base + uintptr(names[i]))
		if funcName == name {
			ord := ordinals[i]
			if int(ord) >= len(functions) {
				return 0
			}
			return base + uintptr(functions[ord])
		}
	}

	return 0
}

// unicodeToString converts a Windows UNICODE_STRING to a Go string.
func unicodeToString(buf *uint16, length uint16) string {
	if buf == nil || length == 0 {
		return ""
	}
	// length is in bytes, not characters.
	n := int(length) / 2
	s := make([]rune, n)
	for i := 0; i < n; i++ {
		s[i] = rune(*(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(buf)) + uintptr(i)*2)))
	}
	return string(s)
}

// cStringAt reads a null-terminated C string at the given address.
//
//go:nosplit
func cStringAt(addr uintptr) string {
	p := (*byte)(unsafe.Pointer(addr))
	n := 0
	for *(*byte)(unsafe.Pointer(addr + uintptr(n))) != 0 {
		n++
	}
	b := unsafe.Slice(p, n)
	return string(b)
}

// equalsIgnoreCase compares two strings case-insensitively (ASCII only).
func equalsIgnoreCase(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		c1, c2 := a[i], b[i]
		if c1 >= 'A' && c1 <= 'Z' {
			c1 += 32
		}
		if c2 >= 'A' && c2 <= 'Z' {
			c2 += 32
		}
		if c1 != c2 {
			return false
		}
	}
	return true
}
