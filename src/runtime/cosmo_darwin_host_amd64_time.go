// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

import "unsafe"

const clockMonotonicDarwin = 6

//go:nosplit
func cosmoDarwinClockGettime(clock int32) (timespec, bool) {
	var ts timespec
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.clockGettime == 0 {
		return ts, false
	}
	r0 := int64(syslibCall2(syslib.clockGettime, uintptr(clock), uintptr(unsafe.Pointer(&ts))))
	return ts, r0 == 0
}

//go:nosplit
func cosmoDarwinNanosleep(ns int64) {
	var ts timespec
	ts.setNsec(ns)
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib != nil && syslib.nanosleep != 0 {
		syslibCall2(syslib.nanosleep, uintptr(unsafe.Pointer(&ts)), 0)
	}
}

//go:nosplit
func cosmoDarwinNanotime() int64 {
	ts, ok := cosmoDarwinClockGettime(clockMonotonicDarwin)
	if !ok {
		return 0
	}
	return ts.tv_sec*1e9 + ts.tv_nsec
}

//go:nosplit
func cosmoDarwinWalltime() (sec int64, nsec int32) {
	ts, ok := cosmoDarwinClockGettime(0)
	if !ok {
		return 0, 0
	}
	return ts.tv_sec, int32(ts.tv_nsec)
}
