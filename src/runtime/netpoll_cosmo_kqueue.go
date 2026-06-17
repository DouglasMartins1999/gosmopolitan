// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (arm64 || amd64)

package runtime

import (
	"internal/goarch"
	"unsafe"
)

func netpollinitKqueue() {
	kqfd = kqueue()
	if kqfd < 0 {
		println("runtime: kqueue failed with", -kqfd)
		throw("runtime: netpollinit failed")
	}
	closeonexec(kqfd)
	// Register EVFILT_USER wakeup event.
	var ev keventt
	ev.ident = 0xee1eb9f4
	ev.filter = _EVFILT_USER
	ev.flags = _EV_ADD | _EV_CLEAR
	for {
		n := kevent(kqfd, &ev, 1, nil, 0, nil)
		if n == 0 {
			break
		}
		if n == -_EINTR {
			continue
		}
		println("runtime: kevent for EVFILT_USER failed with", -n)
		throw("runtime: kevent failed")
	}
}

func netpollIsPollDescriptorKqueue(fd uintptr) bool {
	return fd == uintptr(kqfd)
}

func netpollopenKqueue(fd uintptr, pd *pollDesc) uintptr {
	var ev [2]keventt
	*(*uintptr)(unsafe.Pointer(&ev[0].ident)) = fd
	ev[0].filter = _EVFILT_READ
	ev[0].flags = _EV_ADD | _EV_CLEAR
	ev[0].fflags = 0
	ev[0].data = 0

	if goarch.PtrSize == 4 {
		ev[0].udata = (*byte)(unsafe.Pointer(pd))
	} else {
		tp := taggedPointerPack(unsafe.Pointer(pd), pd.fdseq.Load())
		ev[0].udata = (*byte)(unsafe.Pointer(uintptr(tp)))
	}
	ev[1] = ev[0]
	ev[1].filter = _EVFILT_WRITE
	n := kevent(kqfd, &ev[0], 2, nil, 0, nil)
	if n < 0 {
		return uintptr(-n)
	}
	return 0
}

func netpollcloseKqueue(fd uintptr) uintptr {
	// kqueue auto-unregisters on fd close.
	return 0
}

//go:nowritebarrierrec
func netpollBreakKqueue() {
	if !netpollWakeSig.CompareAndSwap(0, 1) {
		return
	}
	var ev keventt
	ev.ident = 0xee1eb9f4
	ev.filter = _EVFILT_USER
	ev.fflags = _NOTE_TRIGGER
	for {
		n := kevent(kqfd, &ev, 1, nil, 0, nil)
		if n == 0 {
			break
		}
		if n == -_EINTR {
			continue
		}
		println("runtime: netpollBreak write failed with", -n)
		throw("runtime: netpollBreak write failed")
	}
}

//go:nowritebarrierrec
func netpollKqueue(delay int64) (gList, int32) {
	if kqfd == -1 {
		return gList{}, 0
	}
	var tp *timespec
	var ts timespec
	if delay < 0 {
		tp = nil
	} else if delay == 0 {
		tp = &ts
	} else {
		ts.setNsec(delay)
		if ts.tv_sec > 1e6 {
			ts.tv_sec = 1e6
		}
		tp = &ts
	}
	var events [64]keventt
retry:
	n := kevent(kqfd, nil, 0, &events[0], int32(len(events)), tp)
	if n < 0 {
		if n != -_EINTR && n != -_ETIMEDOUT {
			println("runtime: kevent on fd", kqfd, "failed with", -n)
			throw("runtime: netpoll failed")
		}
		if delay > 0 {
			return gList{}, 0
		}
		goto retry
	}
	var toRun gList
	delta := int32(0)
	for i := int32(0); i < n; i++ {
		ev := &events[i]

		// Check for wakeup event.
		if ev.filter == _EVFILT_USER && ev.ident == 0xee1eb9f4 {
			isBlocking := delay != 0
			if !isBlocking {
				// Got wrong thread, relay.
				netpollBreakKqueue()
			}
			if isBlocking {
				netpollWakeSig.Store(0)
			}
			continue
		}

		var mode int32
		switch ev.filter {
		case _EVFILT_READ:
			mode += 'r'
			if ev.flags&_EV_EOF != 0 {
				mode += 'w'
			}
		case _EVFILT_WRITE:
			mode += 'w'
		}
		if mode != 0 {
			var pd *pollDesc
			var tag uintptr
			if goarch.PtrSize == 4 {
				pd = (*pollDesc)(unsafe.Pointer(ev.udata))
				tag = 0
			} else {
				tp := taggedPointer(uintptr(unsafe.Pointer(ev.udata)))
				pd = (*pollDesc)(tp.pointer())
				tag = tp.tag()
				if pd.fdseq.Load() != tag {
					continue
				}
			}
			pd.setEventErr(ev.flags == _EV_ERROR, tag)
			delta += netpollready(&toRun, pd, mode)
		}
	}
	return toRun, delta
}
