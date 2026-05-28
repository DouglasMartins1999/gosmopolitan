// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

import "unsafe"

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
	// __hostos is a global int set by Cosmopolitan at startup.
	return *(*uint32)(unsafe.Pointer(&libc___hostos))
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

//go:linkname libc___hostos __hostos
var libc___hostos uint32
