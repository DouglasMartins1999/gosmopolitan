// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

import (
	"internal/goarch"
	"internal/runtime/atomic"
	"unsafe"
)

const (
	cosmoNetpollSourceReady = iota + 1
	cosmoNetpollSourceBreak
)

const (
	cosmoNetpollSourceBits  = 4
	cosmoNetpollSourceMasks = 1<<cosmoNetpollSourceBits - 1

	cosmoInvalidHandleValue = ^uintptr(0)
	cosmoDwordMax           = 0xffffffff
	cosmoInfinite           = 0xffffffff
)

type cosmoHostOverlapped struct {
	Internal     uintptr
	InternalHigh uintptr
	Offset       uint32
	OffsetHigh   uint32
	HEvent       uintptr
}

type cosmoPollOperation struct {
	o    cosmoHostOverlapped
	pd   *pollDesc
	mode int32
	nfd  *cosmoNetpollFd
}

var (
	cosmoIocpHandle     uintptr = cosmoInvalidHandleValue
	cosmoNetpollWakeSig atomic.Uint32
	cosmoNetpollFdLock  mutex
	cosmoNetpollFds     map[uintptr]*cosmoNetpollFd
	cosmoNetpollRetired []*cosmoNetpollFd
)

type cosmoNetpollFd struct {
	pd      *pollDesc
	pending uintptr
	ro      cosmoPollOperation
	wo      cosmoPollOperation
}

func cosmoPackNetpollKey(source uint8, pd *pollDesc) uintptr {
	if source > (1<<cosmoNetpollSourceBits)-1 {
		throw("runtime: source value is too large")
	}
	if goarch.PtrSize == 4 {
		return uintptr(unsafe.Pointer(pd))<<cosmoNetpollSourceBits | uintptr(source)
	}
	return uintptr(taggedPointerPack(unsafe.Pointer(pd), uintptr(source)))
}

func cosmoUnpackNetpollSource(key uintptr) uint8 {
	if goarch.PtrSize == 4 {
		return uint8(key & cosmoNetpollSourceMasks)
	}
	return uint8(taggedPointer(key).tag())
}

type cosmoOverlappedEntry struct {
	key      uintptr
	ov       *cosmoHostOverlapped
	internal uintptr
	qty      uint32
}

func cosmoPollOperationFromEntry(e *cosmoOverlappedEntry) (*pollDesc, int32) {
	if e.ov == nil {
		return nil, 0
	}
	op := (*cosmoPollOperation)(unsafe.Pointer(e.ov))
	nfd := op.nfd
	if nfd == nil {
		return nil, 0
	}
	lock(&cosmoNetpollFdLock)
	pd := op.pd
	mode := op.mode
	var keyMatch bool
	if goarch.PtrSize == 4 {
		keyMatch = e.key&^cosmoNetpollSourceMasks == uintptr(unsafe.Pointer(pd))<<cosmoNetpollSourceBits
	} else {
		keyMatch = (*pollDesc)(taggedPointer(e.key).pointer()) == pd
	}
	if nfd.pending > 0 {
		nfd.pending--
	}
	unlock(&cosmoNetpollFdLock)
	if !keyMatch || pd == nil {
		return nil, 0
	}
	return pd, mode
}

func netpollinit() {
	if cosmoIsWindows() {
		if goarch.ArchFamily != goarch.AMD64 {
			return
		}
		cosmoNetpollFds = make(map[uintptr]*cosmoNetpollFd)
		cosmoIocpHandle = cosmoStdcallNoG(_CreateIoCompletionPort, cosmoInvalidHandleValue, 0, 0, cosmoDwordMax)
		if cosmoIocpHandle == 0 {
			throw("runtime: netpollinit failed")
		}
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
		if goarch.ArchFamily != goarch.AMD64 {
			return false
		}
		return fd == cosmoIocpHandle
	}
	if cosmoIsDarwin() {
		return netpollIsPollDescriptorKqueue(fd)
	}
	return netpollIsPollDescriptorEpoll(fd)
}

func netpollopen(fd uintptr, pd *pollDesc) uintptr {
	if cosmoIsWindows() {
		if goarch.ArchFamily != goarch.AMD64 {
			return 0
		}
		cosmoNetpollCleanRetired()
		key := cosmoPackNetpollKey(cosmoNetpollSourceReady, pd)
		if cosmoStdcallNoG(_CreateIoCompletionPort, fd, cosmoIocpHandle, key, 0) == 0 {
			return 1
		}
		nfd := &cosmoNetpollFd{pd: pd}
		nfd.ro.pd = pd
		nfd.ro.mode = 'r'
		nfd.ro.nfd = nfd
		nfd.wo.pd = pd
		nfd.wo.mode = 'w'
		nfd.wo.nfd = nfd
		lock(&cosmoNetpollFdLock)
		cosmoNetpollFds[fd] = nfd
		unlock(&cosmoNetpollFdLock)
		return 0
	}
	if cosmoIsDarwin() {
		return netpollopenKqueue(fd, pd)
	}
	return netpollopenEpoll(fd, pd)
}

func netpollclose(fd uintptr) uintptr {
	if cosmoIsWindows() {
		if goarch.ArchFamily == goarch.AMD64 {
			lock(&cosmoNetpollFdLock)
			if nfd := cosmoNetpollFds[fd]; nfd != nil {
				nfd.pd = nil
				nfd.ro.pd = nil
				nfd.wo.pd = nil
				// Preserve operation storage after close until all queued
				// manual completions have been observed by netpoll.
				if nfd.pending != 0 {
					cosmoNetpollRetired = append(cosmoNetpollRetired, nfd)
				}
				delete(cosmoNetpollFds, fd)
			}
			cosmoNetpollCleanRetiredLocked()
			unlock(&cosmoNetpollFdLock)
		}
		return 0
	}
	if cosmoIsDarwin() {
		return netpollcloseKqueue(fd)
	}
	return netpollcloseEpoll(fd)
}

//go:linkname syscall_runtimeCosmoNetpollReady syscall.runtimeCosmoNetpollReady
func syscall_runtimeCosmoNetpollReady(fd uintptr, mode int32) {
	if !cosmoIsWindows() || goarch.ArchFamily != goarch.AMD64 || cosmoIocpHandle == cosmoInvalidHandleValue {
		return
	}
	lock(&cosmoNetpollFdLock)
	nfd := cosmoNetpollFds[fd]
	if nfd == nil {
		unlock(&cosmoNetpollFdLock)
		return
	}
	var op *cosmoPollOperation
	if mode == 'r' {
		op = &nfd.ro
	} else if mode == 'w' {
		op = &nfd.wo
	} else {
		unlock(&cosmoNetpollFdLock)
		return
	}
	nfd.pending++
	key := cosmoPackNetpollKey(cosmoNetpollSourceReady, nfd.pd)
	unlock(&cosmoNetpollFdLock)
	if cosmoStdcallNoG(_PostQueuedCompletionStatus, cosmoIocpHandle, 0, key, uintptr(unsafe.Pointer(&op.o))) == 0 {
		lock(&cosmoNetpollFdLock)
		if nfd.pending > 0 {
			nfd.pending--
		}
		unlock(&cosmoNetpollFdLock)
	}
}

func cosmoNetpollCleanRetired() {
	lock(&cosmoNetpollFdLock)
	cosmoNetpollCleanRetiredLocked()
	unlock(&cosmoNetpollFdLock)
}

func cosmoNetpollCleanRetiredLocked() {
	dst := 0
	for _, nfd := range cosmoNetpollRetired {
		if nfd.pending != 0 {
			cosmoNetpollRetired[dst] = nfd
			dst++
		}
	}
	for i := dst; i < len(cosmoNetpollRetired); i++ {
		cosmoNetpollRetired[i] = nil
	}
	cosmoNetpollRetired = cosmoNetpollRetired[:dst]
}

//go:nowritebarrierrec
func netpollBreak() {
	if cosmoIsWindows() {
		if goarch.ArchFamily != goarch.AMD64 {
			return
		}
		if !cosmoNetpollWakeSig.CompareAndSwap(0, 1) {
			return
		}
		key := cosmoPackNetpollKey(cosmoNetpollSourceBreak, nil)
		if cosmoStdcallNoG(_PostQueuedCompletionStatus, cosmoIocpHandle, 0, key, 0) == 0 {
			throw("runtime: netpoll: PostQueuedCompletionStatus failed")
		}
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
		if goarch.ArchFamily != goarch.AMD64 {
			return gList{}, 0
		}
		if cosmoIocpHandle == cosmoInvalidHandleValue {
			return gList{}, 0
		}
		var wait uint32
		if delay < 0 {
			wait = cosmoInfinite
		} else if delay == 0 {
			wait = 0
		} else if delay < 1e6 {
			wait = 1
		} else {
			if delay >= 1e15 {
				delay = 1e15
			}
			wait = uint32(delay / 1e6)
		}
		var entries [64]cosmoOverlappedEntry
		n := len(entries) / int(gomaxprocs)
		if n < 8 {
			n = 8
		}
		mp := getg().m
		if delay != 0 {
			mp.blocked = true
		}
		if cosmoStdcallNoG(_GetQueuedCompletionStatusEx, cosmoIocpHandle, uintptr(unsafe.Pointer(&entries[0])), uintptr(n), uintptr(unsafe.Pointer(&n)), uintptr(wait), 0) == 0 {
			mp.blocked = false
			return gList{}, 0
		}
		mp.blocked = false
		var toRun gList
		delta := int32(0)
		for i := 0; i < n; i++ {
			e := &entries[i]
			switch cosmoUnpackNetpollSource(e.key) {
			case cosmoNetpollSourceReady:
				pd, mode := cosmoPollOperationFromEntry(e)
				if pd == nil {
					continue
				}
				if mode != 'r' && mode != 'w' {
					throw("runtime: netpoll failed")
				}
				delta += netpollready(&toRun, pd, mode)
			case cosmoNetpollSourceBreak:
				cosmoNetpollWakeSig.Store(0)
				if delay == 0 {
					netpollBreak()
				}
			default:
				throw("runtime: netpoll failed")
			}
		}
		return toRun, delta
	}
	if cosmoIsDarwin() {
		return netpollKqueue(delay)
	}
	return netpollEpoll(delay)
}
