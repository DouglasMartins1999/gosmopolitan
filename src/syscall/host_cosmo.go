// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/goarch"
	"internal/runtime/syscall/cosmo"
	"unsafe"
)

//go:linkname runtimeWrite runtime.write
func runtimeWrite(fd uintptr, p unsafe.Pointer, n int32) int32

func cosmoHostWrite(fd int, p unsafe.Pointer, n int) (int, Errno, bool) {
	if goarch.ArchFamily != goarch.AMD64 {
		return 0, 0, false
	}
	if cosmoRefreshHostState()&cosmo.HOSTWINDOWS == 0 {
		return 0, 0, false
	}
	ret := runtimeWrite(uintptr(fd), p, int32(n))
	if ret < 0 {
		return 0, EIO, true
	}
	return int(ret), 0, true
}
