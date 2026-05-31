// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

import (
	"internal/goarch"
	"internal/runtime/atomic"
	"internal/runtime/syscall/cosmo"
	"unsafe"
)

var (
	epfd           int32         = -1 // epoll descriptor (Linux)
	kqfd           int32         = -1 // kqueue descriptor (Darwin)
	netpollEventFd uintptr            // eventfd for netpollBreak (Linux)
	netpollWakeSig atomic.Uint32      // used to avoid duplicate calls of netpollBreak
)

// netpollIsKqueue returns true if we should use kqueue (Darwin host).
func netpollIsKqueue() bool {
	return cosmoIsDarwin()
}

func netpollinit() {
	if netpollIsKqueue() {
		netpollinitKqueue()
	} else {
		netpollinitEpoll()
	}
}

func netpollIsPollDescriptor(fd uintptr) bool {
	if netpollIsKqueue() {
		return fd == uintptr(kqfd)
	}
	return fd == uintptr(epfd) || fd == netpollEventFd
}

func netpollopen(fd uintptr, pd *pollDesc) uintptr {
	if netpollIsKqueue() {
		return netpollopenKqueue(fd, pd)
	}
	return netpollopenEpoll(fd, pd)
}

func netpollclose(fd uintptr) uintptr {
	if netpollIsKqueue() {
		return netpollcloseKqueue(fd)
	}
	return netpollcloseEpoll(fd)
}

func netpollarm(pd *pollDesc, mode int) {
	throw("runtime: unused")
}

func netpollBreak() {
	if netpollIsKqueue() {
		netpollBreakKqueue()
	} else {
		netpollBreakEpoll()
	}
}

func netpoll(delay int64) (gList, int32) {
	if netpollIsKqueue() {
		return netpollKqueue(delay)
	}
	return netpollEpoll(delay)
}

// --- kqueue implementation (Darwin host) ---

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
		ev[0].udata = (*byte)(noescape(unsafe.Pointer(uintptr(tp))))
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
		tp = (*timespec)(noescape(unsafe.Pointer(&ts)))
	} else {
		ts.setNsec(delay)
		if ts.tv_sec > 1e6 {
			ts.tv_sec = 1e6
		}
		tp = (*timespec)(noescape(unsafe.Pointer(&ts)))
	}
	var events [64]keventt
retry:
	n := kevent(kqfd, nil, 0, (*keventt)(noescape(unsafe.Pointer(&events[0]))), int32(len(events)), tp)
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

// --- epoll implementation (Linux host) ---

func netpollinitEpoll() {
	var errno uintptr
	epfd, errno = cosmo.EpollCreate1(cosmo.EPOLL_CLOEXEC)
	if errno != 0 {
		println("runtime: epollcreate failed with", errno)
		throw("runtime: netpollinit failed")
	}
	efd, errno := cosmo.Eventfd(0, cosmo.EFD_CLOEXEC|cosmo.EFD_NONBLOCK)
	if errno != 0 {
		println("runtime: eventfd failed with", errno)
		throw("runtime: eventfd failed")
	}
	ev := cosmo.EpollEvent{
		Events: cosmo.EPOLLIN,
	}
	*(**uintptr)(unsafe.Pointer(&ev.Data)) = &netpollEventFd
	errno = cosmo.EpollCtl(epfd, cosmo.EPOLL_CTL_ADD, efd, &ev)
	if errno != 0 {
		println("runtime: epollctl failed with", errno)
		throw("runtime: epollctl failed")
	}
	netpollEventFd = uintptr(efd)
}

func netpollopenEpoll(fd uintptr, pd *pollDesc) uintptr {
	var ev cosmo.EpollEvent
	ev.Events = cosmo.EPOLLIN | cosmo.EPOLLOUT | cosmo.EPOLLRDHUP | cosmo.EPOLLET
	tp := taggedPointerPack(unsafe.Pointer(pd), pd.fdseq.Load())
	*(*taggedPointer)(unsafe.Pointer(&ev.Data)) = tp
	return cosmo.EpollCtl(epfd, cosmo.EPOLL_CTL_ADD, int32(fd), &ev)
}

func netpollcloseEpoll(fd uintptr) uintptr {
	var ev cosmo.EpollEvent
	return cosmo.EpollCtl(epfd, cosmo.EPOLL_CTL_DEL, int32(fd), &ev)
}

func netpollBreakEpoll() {
	if !netpollWakeSig.CompareAndSwap(0, 1) {
		return
	}
	var one uint64 = 1
	oneSize := int32(unsafe.Sizeof(one))
	for {
		n := write(netpollEventFd, noescape(unsafe.Pointer(&one)), oneSize)
		if n == oneSize {
			break
		}
		if n == -_EINTR {
			continue
		}
		if n == -_EAGAIN {
			return
		}
		println("runtime: netpollBreak write failed with", -n)
		throw("runtime: netpollBreak write failed")
	}
}

func netpollEpoll(delay int64) (gList, int32) {
	if epfd == -1 {
		return gList{}, 0
	}
	var waitms int32
	if delay < 0 {
		waitms = -1
	} else if delay == 0 {
		waitms = 0
	} else if delay < 1e6 {
		waitms = 1
	} else if delay < 1e15 {
		waitms = int32(delay / 1e6)
	} else {
		waitms = 1e9
	}
	var events [128]cosmo.EpollEvent
retry:
	n, errno := cosmo.EpollWait(epfd, events[:], int32(len(events)), waitms)
	if errno != 0 {
		if errno != _EINTR {
			println("runtime: epollwait on fd", epfd, "failed with", errno)
			throw("runtime: netpoll failed")
		}
		if waitms > 0 {
			return gList{}, 0
		}
		goto retry
	}
	var toRun gList
	delta := int32(0)
	for i := int32(0); i < n; i++ {
		ev := events[i]
		if ev.Events == 0 {
			continue
		}

		if *(**uintptr)(unsafe.Pointer(&ev.Data)) == &netpollEventFd {
			if ev.Events != cosmo.EPOLLIN {
				println("runtime: netpoll: eventfd ready for", ev.Events)
				throw("runtime: netpoll: eventfd ready for something unexpected")
			}
			if delay != 0 {
				var one uint64
				read(int32(netpollEventFd), noescape(unsafe.Pointer(&one)), int32(unsafe.Sizeof(one)))
				netpollWakeSig.Store(0)
			}
			continue
		}

		var mode int32
		if ev.Events&(cosmo.EPOLLIN|cosmo.EPOLLRDHUP|cosmo.EPOLLHUP|cosmo.EPOLLERR) != 0 {
			mode += 'r'
		}
		if ev.Events&(cosmo.EPOLLOUT|cosmo.EPOLLHUP|cosmo.EPOLLERR) != 0 {
			mode += 'w'
		}
		if mode != 0 {
			tp := *(*taggedPointer)(unsafe.Pointer(&ev.Data))
			pd := (*pollDesc)(tp.pointer())
			tag := tp.tag()
			if pd.fdseq.Load() == tag {
				pd.setEventErr(ev.Events == cosmo.EPOLLERR, tag)
				delta += netpollready(&toRun, pd, mode)
			}
		}
	}
	return toRun, delta
}
