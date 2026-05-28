// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

// Package nt provides access to Windows NT API functions via
// Cosmopolitan Libc's Windows emulation layer.
// On ARM64, Windows is not supported - all functions return errors.
package nt

import (
	"fmt"
)

var errWindowsNotSupported = fmt.Errorf("nt: Windows is not supported on ARM64")

// LoadLibrary loads a DLL into the process address space.
func LoadLibrary(name string) (uintptr, error) {
	return 0, errWindowsNotSupported
}

// FreeLibrary frees a loaded DLL.
func FreeLibrary(h uintptr) error {
	return errWindowsNotSupported
}

// GetProcAddress returns the address of an exported function.
func GetProcAddress(h uintptr, name string) (uintptr, error) {
	return 0, errWindowsNotSupported
}

// SyscallN calls a function with the given arguments.
func SyscallN(trap uintptr, args ...uintptr) (r1, r2 uintptr, err error) {
	return 0, 0, errWindowsNotSupported
}

// UTF16PtrFromString converts a Go string to a UTF-16 pointer.
func UTF16PtrFromString(s string) (*uint16, error) {
	return nil, errWindowsNotSupported
}

// BytePtrFromString converts a Go string to a byte pointer.
func BytePtrFromString(s string) (*byte, error) {
	buf := make([]byte, len(s)+1)
	copy(buf, s)
	return &buf[0], nil
}

// GetLastError returns the last Windows error code.
func GetLastError() uint32 {
	return 0
}
