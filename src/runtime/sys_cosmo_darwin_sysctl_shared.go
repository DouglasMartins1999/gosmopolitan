// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

import "unsafe"

//go:nosplit
func sysctlbynameInt32DarwinHost(name *byte) (ret int32, out int32) {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.sysctlbyname == 0 {
		return -_ENOSYS, 0
	}
	if cosmoDarwinSysctlbynameFn == 0 {
		cosmoDarwinSysctlbynameFn = syslib.sysctlbyname
	}
	var size uintptr = 4
	out = 0
	ret = int32(g0_cosmoDarwinSysctlbyname(
		uintptr(unsafe.Pointer(name)),
		uintptr(unsafe.Pointer(&out)),
		uintptr(unsafe.Pointer(&size)),
		0,
		0,
	))
	return ret, out
}
