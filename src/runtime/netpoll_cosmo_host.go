// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

func netpollinit() {
	if cosmoIsWindows() {
		return
	}
	if cosmoIsDarwin() {
		netpollinitKqueue()
		return
	}
	netpollinitEpoll()
}

func netpollIsPollDescriptor(fd uintptr) bool {
	if cosmoIsWindows() {
		return false
	}
	if cosmoIsDarwin() {
		return netpollIsPollDescriptorKqueue(fd)
	}
	return netpollIsPollDescriptorEpoll(fd)
}

func netpollopen(fd uintptr, pd *pollDesc) uintptr {
	if cosmoIsWindows() {
		return 0
	}
	if cosmoIsDarwin() {
		return netpollopenKqueue(fd, pd)
	}
	return netpollopenEpoll(fd, pd)
}

func netpollclose(fd uintptr) uintptr {
	if cosmoIsWindows() {
		return 0
	}
	if cosmoIsDarwin() {
		return netpollcloseKqueue(fd)
	}
	return netpollcloseEpoll(fd)
}

//go:nowritebarrierrec
func netpollBreak() {
	if cosmoIsWindows() {
		return
	}
	if cosmoIsDarwin() {
		netpollBreakKqueue()
		return
	}
	netpollBreakEpoll()
}

//go:nowritebarrierrec
func netpoll(delay int64) (gList, int32) {
	if cosmoIsWindows() {
		if delay > 0 {
			if delay < 1e6 {
				usleep(1000)
			} else if delay < 1e15 {
				usleep(uint32(delay / 1e3))
			} else {
				usleep(1e6)
			}
			osyield()
		}
		return gList{}, 0
	}
	if cosmoIsDarwin() {
		return netpollKqueue(delay)
	}
	return netpollEpoll(delay)
}
