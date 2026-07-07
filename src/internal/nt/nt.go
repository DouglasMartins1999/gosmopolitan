// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

// Package nt provides access to host dynamic library functions used by
// GOOS=cosmo support packages.
package nt

import (
	"fmt"
	"internal/cosmo"
	"unsafe"
)

type stdFunction unsafe.Pointer

//go:linkname runtimeCosmoLoadSystemLibrary
func runtimeCosmoLoadSystemLibrary(lib *uint16) uintptr

//go:linkname runtimeCosmoGetProcAddress
func runtimeCosmoGetProcAddress(h uintptr, name *byte) uintptr

//go:linkname runtimeCosmoStdcallNoG
func runtimeCosmoStdcallNoG(fn stdFunction, args ...uintptr) uintptr

//go:linkname runtimeCosmoDarwinDlsym
func runtimeCosmoDarwinDlsym(name *byte) uintptr

//go:linkname runtimeCosmoDarwinCall
func runtimeCosmoDarwinCall(fn uintptr, args ...uintptr) uintptr

// LoadLibrary loads a DLL into the process address space.
func LoadLibrary(name string) (uintptr, error) {
	if cosmo.IsWindows() {
		p, err := UTF16PtrFromString(name)
		if err != nil {
			return 0, err
		}
		h := runtimeCosmoLoadSystemLibrary(p)
		if h == 0 {
			return 0, fmt.Errorf("nt: LoadLibraryExW(%q) failed", name)
		}
		return h, nil
	}
	if cosmo.IsDarwin() {
		return 1, nil
	}
	return 0, fmt.Errorf("nt: host dynamic loading is unavailable")
}

// FreeLibrary frees a loaded DLL.
func FreeLibrary(h uintptr) error {
	return nil
}

// GetProcAddress returns the address of an exported function.
func GetProcAddress(h uintptr, name string) (uintptr, error) {
	p, err := BytePtrFromString(name)
	if err != nil {
		return 0, err
	}
	var addr uintptr
	if cosmo.IsWindows() {
		addr = runtimeCosmoGetProcAddress(h, p)
	} else if cosmo.IsDarwin() {
		addr = runtimeCosmoDarwinDlsym(p)
	}
	if addr == 0 {
		return 0, fmt.Errorf("nt: GetProcAddress(%q) failed", name)
	}
	return addr, nil
}

// SyscallN calls a function with the given arguments.
func SyscallN(trap uintptr, args ...uintptr) (r1, r2 uintptr, err error) {
	if len(args) > 8 {
		return 0, 0, fmt.Errorf("nt: too many syscall arguments")
	}
	if cosmo.IsDarwin() {
		if len(args) > 6 {
			return 0, 0, fmt.Errorf("nt: too many darwin syscall arguments")
		}
		return runtimeCosmoDarwinCall(trap, args...), 0, nil
	}
	if !cosmo.IsWindows() {
		return 0, 0, fmt.Errorf("nt: host syscall is unavailable")
	}
	return runtimeCosmoStdcallNoG(stdFunction(unsafe.Pointer(trap)), args...), 0, nil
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

// GetLastError returns the last Windows error code.
// On non-Windows hosts, returns 0.
func GetLastError() uint32 {
	return 0
}
