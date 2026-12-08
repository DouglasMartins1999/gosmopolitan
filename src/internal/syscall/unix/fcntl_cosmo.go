// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import (
	"syscall"
	_ "unsafe" // for go:linkname
)

// Implemented in the runtime package.
//
//go:linkname fcntl runtime.fcntl
func fcntl(fd int32, cmd int32, arg int32) (int32, int32)

func Fcntl(fd int, cmd int, arg int) (int, error) {
	if syscall.CosmoDarwinHost() {
		return syscall.Fcntl(fd, cmd, arg)
	}
	// The Windows host has no descriptor-level fcntl. Issuing the raw Linux
	// syscall here is fatal under x64 emulation on Windows ARM64 (xtajit
	// fail-fasts with c0000409). os.newFile only probes F_GETFL to learn the
	// flags and works with 0, so report a plain blocking descriptor instead.
	if syscall.CosmoHostWindows() {
		if fd < 0 {
			return -1, syscall.EBADF
		}
		return 0, nil
	}
	val, errno := fcntl(int32(fd), int32(cmd), int32(arg))
	if val == -1 {
		return int(val), syscall.Errno(errno)
	}
	return int(val), nil
}
