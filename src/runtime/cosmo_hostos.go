// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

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
	return libc___hostos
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
//
//go:nosplit
func CosmoHostOS() uint32 {
	return cosmoHostOS()
}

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

// __hostos is a global int set by Cosmopolitan at startup.
// When building standalone Go binaries (CGO_ENABLED=0), the APE loader
// sets this via register x3 before jumping to the Go entry point.
var libc___hostos uint32 = _HOSTLINUX

// __syslib points at the Apple Silicon APE loader's Syslib table when
// running on Darwin. Other hosts leave it nil.
var libc___syslib uintptr

// CosmoSyslib returns the Syslib pointer for Darwin APE binaries.
// This is used by runtime functions that need to call loader services.
//
//go:nosplit
func CosmoSyslib() uintptr {
	return libc___syslib
}
