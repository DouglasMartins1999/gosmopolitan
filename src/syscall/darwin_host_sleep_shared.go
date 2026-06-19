// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"unsafe"

	"internal/runtime/syscall/cosmo"
)

func darwinHostSleepNs(ns int64) Errno {
	if ns <= 0 {
		return 0
	}
	tv := NsecToTimeval(ns)
	r0, _, errno := cosmo.RawSyscallDarwin(darwinSYS_SELECT, 0, 0, 0, 0, uintptr(unsafe.Pointer(&tv)), 0)
	if int64(r0) < 0 {
		return Errno(errno)
	}
	return 0
}
