// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

import (
	"internal/runtime/atomic"
)

var (
	epfd           int32         = -1 // epoll descriptor (Linux)
	kqfd           int32         = -1 // kqueue descriptor (Darwin)
	netpollEventFd uintptr            // eventfd for netpollBreak (Linux)
	netpollWakeSig atomic.Uint32      // used to avoid duplicate calls of netpollBreak
)

func netpollarm(pd *pollDesc, mode int) {
	throw("runtime: unused")
}
