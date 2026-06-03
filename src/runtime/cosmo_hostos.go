// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

import "unsafe"

var _ = unsafe.Pointer(nil)

// Cosmopolitan Libc sets __hostos at startup to indicate which
// operating system the binary is actually running on.
//
// Values from libc/dce.h:
//
//	_HOSTLINUX   = 1
//	_HOSTMETAL   = 2
//	_HOSTWINDOWS = 4
//	_HOSTXNU     = 8
//	_HOSTOPENBSD = 16
//	_HOSTFREEBSD = 32
//	_HOSTNETBSD  = 64

//go:nosplit
func cosmoHostOS() uint32 {
	return CosmoHostOS()
}

//go:nosplit
func cosmoIsLinux() bool {
	return cosmoHostOS()&_HOSTLINUX != 0
}

//go:nosplit
func cosmoIsWindows() bool {
	return cosmoHostOS()&_HOSTWINDOWS != 0
}

//go:nosplit
func cosmoIsDarwin() bool {
	return cosmoHostOS()&_HOSTXNU != 0
}

//go:nosplit
func runtimeCosmoIsDarwinHost() bool {
	return cosmoIsDarwin()
}

// CosmoHostOS exposes the effective Cosmopolitan host OS to low-level
// packages that can't import runtime directly.
// Implemented in assembly (sys_cosmo_arm64.s) to allow //go:linkname from
// other packages.
//
//go:nosplit
func CosmoHostOS() uint32

//go:nosplit
func CosmoSyslib() uintptr

//go:nosplit
func cosmoIsFreeBSD() bool {
	return cosmoHostOS()&_HOSTFREEBSD != 0
}

//go:nosplit
func cosmoIsOpenBSD() bool {
	return cosmoHostOS()&_HOSTOPENBSD != 0
}

//go:nosplit
func cosmoIsNetBSD() bool {
	return cosmoHostOS()&_HOSTNETBSD != 0
}

const (
	_HOSTLINUX   = 1
	_HOSTMETAL   = 2
	_HOSTWINDOWS = 4
	_HOSTXNU     = 8
	_HOSTOPENBSD = 16
	_HOSTFREEBSD = 32
	_HOSTNETBSD  = 64
)

// __syslib points at the Apple Silicon APE loader's Syslib table when
// running on Darwin. Other hosts leave it nil.
// Accessed from assembly via absolute addressing to avoid a Go linker
// bug on arm64 where PCREL relocations resolve to wrong offsets.
var libc___syslib uintptr
