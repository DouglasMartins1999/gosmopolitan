// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

// Windows is not supported on arm64 via Cosmopolitan.
// These stubs allow the package to compile but all functions
// return errors or zero values.

package nt

import (
	"fmt"
	"unsafe"
)

func init() {
	// No-op on arm64.
}

func LoadLibrary(name string) (uintptr, error) {
	return 0, fmt.Errorf("nt: Windows not supported on arm64")
}

func FreeLibrary(h uintptr) error {
	return fmt.Errorf("nt: Windows not supported on arm64")
}

func GetProcAddress(h uintptr, name string) (uintptr, error) {
	return 0, fmt.Errorf("nt: Windows not supported on arm64")
}

func SyscallN(trap uintptr, args ...uintptr) (r1, r2 uintptr, err error) {
	return 0, 0, fmt.Errorf("nt: Windows not supported on arm64")
}

func UTF16PtrFromString(s string) (*uint16, error) {
	return nil, fmt.Errorf("nt: Windows not supported on arm64")
}

func BytePtrFromString(s string) (*byte, error) {
	return nil, fmt.Errorf("nt: Windows not supported on arm64")
}

func GetLastError() uint32 {
	return 0
}

func loadlibrary(name unsafe.Pointer) (uintptr, uintptr, uintptr) {
	return 0, 0, 0
}

func freelibrary(h uintptr) (uintptr, uintptr, uintptr) {
	return 0, 0, 0
}

func getprocaddress(h uintptr, name unsafe.Pointer) (uintptr, uintptr, uintptr) {
	return 0, 0, 0
}

func getLastError() uint32 {
	return 0
}
