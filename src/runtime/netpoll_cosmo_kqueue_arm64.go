// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package runtime

func netpollinit() {
	netpollinitKqueue()
}

func netpollIsPollDescriptor(fd uintptr) bool {
	return netpollIsPollDescriptorKqueue(fd)
}

func netpollopen(fd uintptr, pd *pollDesc) uintptr {
	return netpollopenKqueue(fd, pd)
}

func netpollclose(fd uintptr) uintptr {
	return netpollcloseKqueue(fd)
}

//go:nowritebarrierrec
func netpollBreak() {
	netpollBreakKqueue()
}

//go:nowritebarrierrec
func netpoll(delay int64) (gList, int32) {
	return netpollKqueue(delay)
}
