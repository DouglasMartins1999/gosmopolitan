// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

// Package nt provides access to Windows NT API functions via
// Cosmopolitan Libc's Windows emulation layer.
package nt

import (
	"fmt"
	"unsafe"
)

// LoadLibrary loads a DLL into the process address space.
func LoadLibrary(name string) (uintptr, error) {
	p, err := BytePtrFromString(name)
	if err != nil {
		return 0, err
	}
	h, _, _ := loadlibrary(unsafe.Pointer(p))
	if h == 0 {
		return 0, errno()
	}
	return h, nil
}

// FreeLibrary frees a loaded DLL.
func FreeLibrary(h uintptr) error {
	r, _, _ := freelibrary(h)
	if r == 0 {
		return errno()
	}
	return nil
}

// GetProcAddress returns the address of an exported function.
func GetProcAddress(h uintptr, name string) (uintptr, error) {
	p, err := BytePtrFromString(name)
	if err != nil {
		return 0, err
	}
	addr, _, _ := getprocaddress(h, unsafe.Pointer(p))
	if addr == 0 {
		return 0, errno()
	}
	return addr, nil
}

// SyscallN calls a function with the given arguments.
func SyscallN(trap uintptr, args ...uintptr) (r1, r2 uintptr, err error) {
	// This is a simplified implementation that handles up to 6 arguments.
	switch len(args) {
	case 0:
		r1, r2, _ = syscalln0(trap)
	case 1:
		r1, r2, _ = syscalln1(trap, args[0])
	case 2:
		r1, r2, _ = syscalln2(trap, args[0], args[1])
	case 3:
		r1, r2, _ = syscalln3(trap, args[0], args[1], args[2])
	case 4:
		r1, r2, _ = syscalln4(trap, args[0], args[1], args[2], args[3])
	case 5:
		r1, r2, _ = syscalln5(trap, args[0], args[1], args[2], args[3], args[4])
	case 6:
		r1, r2, _ = syscalln6(trap, args[0], args[1], args[2], args[3], args[4], args[5])
	default:
		return 0, 0, errno()
	}
	return r1, r2, nil
}

// UTF16PtrFromString converts a Go string to a UTF-16 pointer.
func UTF16PtrFromString(s string) (*uint16, error) {
	// Simplified implementation for ASCII strings.
	buf := make([]uint16, len(s)+1)
	for i, c := range s {
		buf[i] = uint16(c)
	}
	return &buf[0], nil
}

// BytePtrFromString converts a Go string to a byte pointer.
func BytePtrFromString(s string) (*byte, error) {
	buf := make([]byte, len(s)+1)
	copy(buf, s)
	return &buf[0], nil
}

func errno() error {
	code := getLastError()
	if code == 0 {
		return fmt.Errorf("nt: syscall failed (no error code)")
	}
	return fmt.Errorf("nt: syscall failed (GetLastError=%d)", code)
}

// GetLastError returns the last Windows error code.
// On non-Windows hosts, returns 0.
func GetLastError() uint32 {
	return getLastError()
}

// These directives tell the Go linker about Cosmopolitan libc symbols
// that the assembly trampolines (nt_amd64.s) call.
//
//go:cgo_import_static libc_LoadLibraryA
//go:cgo_import_static libc_FreeLibrary
//go:cgo_import_static libc_GetProcAddress
//go:cgo_import_static libc_GetLastError
//go:cgo_import_static libc___hostos

//go:nosplit
func loadlibrary(name unsafe.Pointer) (uintptr, uintptr, uintptr)

//go:nosplit
func freelibrary(h uintptr) (uintptr, uintptr, uintptr)

//go:nosplit
func getprocaddress(h uintptr, name unsafe.Pointer) (uintptr, uintptr, uintptr)

//go:nosplit
func syscalln0(trap uintptr) (uintptr, uintptr, uintptr)

//go:nosplit
func syscalln1(trap, a1 uintptr) (uintptr, uintptr, uintptr)

//go:nosplit
func syscalln2(trap, a1, a2 uintptr) (uintptr, uintptr, uintptr)

//go:nosplit
func syscalln3(trap, a1, a2, a3 uintptr) (uintptr, uintptr, uintptr)

//go:nosplit
func syscalln4(trap, a1, a2, a3, a4 uintptr) (uintptr, uintptr, uintptr)

//go:nosplit
func syscalln5(trap, a1, a2, a3, a4, a5 uintptr) (uintptr, uintptr, uintptr)

//go:nosplit
func syscalln6(trap, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, uintptr)

//go:nosplit
func getLastError() uint32
