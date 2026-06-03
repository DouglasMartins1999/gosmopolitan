// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package cosmo provides runtime detection of the host operating
// system for Cosmopolitan Libc binaries.
//
// Cosmopolitan binaries are compiled with GOOS=cosmo but can run
// on multiple operating systems. The host OS is detected at runtime
// via the __hostos variable set by Cosmopolitan Libc.
package cosmo

import "unsafe"

// Host OS bitmask values from Cosmopolitan Libc's libc/dce.h.
const (
	HostLinux   = 1
	HostMetal   = 2
	HostWindows = 4
	HostDarwin  = 8  // XNU (macOS)
	HostOpenBSD = 16
	HostFreeBSD = 32
	HostNetBSD  = 64
)

//go:linkname libc___hostos __hostos
var libc___hostos uint32

// hostOS returns the bitmask of the current host operating system.
//
//go:nosplit
func hostOS() uint32 {
	return *(*uint32)(unsafe.Pointer(&libc___hostos))
}

// IsLinux reports whether the binary is running on Linux.
func IsLinux() bool { return hostOS()&HostLinux != 0 }

// IsWindows reports whether the binary is running on Windows.
func IsWindows() bool { return hostOS()&HostWindows != 0 }

// IsDarwin reports whether the binary is running on macOS (XNU).
func IsDarwin() bool { return hostOS()&HostDarwin != 0 }

// IsFreeBSD reports whether the binary is running on FreeBSD.
func IsFreeBSD() bool { return hostOS()&HostFreeBSD != 0 }

// IsOpenBSD reports whether the binary is running on OpenBSD.
func IsOpenBSD() bool { return hostOS()&HostOpenBSD != 0 }

// IsNetBSD reports whether the binary is running on NetBSD.
func IsNetBSD() bool { return hostOS()&HostNetBSD != 0 }

// IsBSD reports whether the binary is running on any BSD variant.
func IsBSD() bool { return IsDarwin() || IsFreeBSD() || IsOpenBSD() || IsNetBSD() }

// HostOS returns the raw host OS bitmask.
func HostOS() uint32 { return hostOS() }
