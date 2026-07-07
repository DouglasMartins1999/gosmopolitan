// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

import (
	"internal/runtime/atomic"
	_ "unsafe" // for go:linkname
)

var (
	epfd           int32         = -1 // epoll descriptor (Linux)
	kqfd           int32         = -1 // kqueue descriptor (Darwin)
	netpollEventFd uintptr            // eventfd for netpollBreak (Linux)
	netpollWakeSig atomic.Uint32      // used to avoid duplicate calls of netpollBreak
)

//go:linkname syscall_runtimeCosmoNetpollArm syscall.runtimeCosmoNetpollArm
func syscall_runtimeCosmoNetpollArm(fd uintptr, mode int32)

func netpollarm(pd *pollDesc, mode int) {
	if cosmoIsWindows() {
		syscall_runtimeCosmoNetpollArm(pd.fd, int32(mode))
	}
}
