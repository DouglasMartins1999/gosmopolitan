// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

func netpollinit() {
	if cosmoIsDarwin() {
		netpollinitKqueue()
		return
	}
	netpollinitEpoll()
}

func netpollIsPollDescriptor(fd uintptr) bool {
	if cosmoIsDarwin() {
		return netpollIsPollDescriptorKqueue(fd)
	}
	return netpollIsPollDescriptorEpoll(fd)
}

func netpollopen(fd uintptr, pd *pollDesc) uintptr {
	if cosmoIsDarwin() {
		return netpollopenKqueue(fd, pd)
	}
	return netpollopenEpoll(fd, pd)
}

func netpollclose(fd uintptr) uintptr {
	if cosmoIsDarwin() {
		return netpollcloseKqueue(fd)
	}
	return netpollcloseEpoll(fd)
}

//go:nowritebarrierrec
func netpollBreak() {
	if cosmoIsDarwin() {
		netpollBreakKqueue()
		return
	}
	netpollBreakEpoll()
}

//go:nowritebarrierrec
func netpoll(delay int64) (gList, int32) {
	if cosmoIsDarwin() {
		return netpollKqueue(delay)
	}
	return netpollEpoll(delay)
}
