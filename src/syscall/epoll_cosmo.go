// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Epoll emulation on Darwin host using select.
//
// Darwin's kqueue is a poor fit for terminal input here: libraries in the
// Crush stack already special-case /dev/tty and fall back to select because
// kqueue reports it unreliably. Keep the emulation small and predictable by
// mirroring that behavior in the syscall layer.
//
//go:build cosmo

package syscall

import (
	"sync"
	"sync/atomic"
	"unsafe"

	"internal/runtime/syscall/cosmo"
)

const epollMaxFD = 1024

const epollPollInterval = 10 * 1_000_000

var epollFDBitmap [epollMaxFD]atomic.Uint32
var epollFDInstances [epollMaxFD]unsafe.Pointer
var epollFDWriteFDs [epollMaxFD]atomic.Int32

type epollInstance struct {
	epfd    int
	wakeFD  int
	closed  uint32
	mu      sync.Mutex
	watches map[int]epollWatch
}

type epollWatch struct {
	data   int32
	events uint32
}

type darwinFdSet struct {
	Bits [32]int32
}

func epollRegister(inst *epollInstance) {
	if inst.epfd < epollMaxFD {
		epollFDInstances[inst.epfd] = unsafe.Pointer(inst)
		epollFDWriteFDs[inst.epfd].Store(int32(inst.wakeFD))
		epollFDBitmap[inst.epfd].Store(1)
	}
}

//go:nosplit
func epollLookup(epfd int) *epollInstance {
	if epfd < 0 || epfd >= epollMaxFD {
		return nil
	}
	raw := atomic.LoadPointer(&epollFDInstances[epfd])
	if raw == nil {
		return nil
	}
	return (*epollInstance)(raw)
}

//go:nosplit
func epollCloseCheck(fd int) bool {
	if fd < 0 || fd >= epollMaxFD {
		return false
	}
	return epollFDBitmap[fd].Load() != 0
}

//go:nosplit
func epollCloseFD(fd int) (uintptr, uintptr, Errno) {
	if fd < 0 || fd >= epollMaxFD || epollFDBitmap[fd].Load() == 0 {
		return 0, 0, 0
	}
	epollFDBitmap[fd].Store(0)
	if inst := epollLookup(fd); inst != nil {
		atomic.StoreUint32(&inst.closed, 1)
	}
	wakeFD := epollFDWriteFDs[fd].Load()
	epollFDWriteFDs[fd].Store(0)
	if wakeFD > 0 {
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(wakeFD), 0, 0, 0, 0, 0)
	}
	return 0, 0, 0
}

//go:nosplit
func handleEpollSyscall(trap, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !CosmoDarwinHost() && !cosmoHostWindows() {
		return 0, 0, ENOSYS
	}
	if trap == SYS_EPOLL_CREATE1 {
		return emulatedEpollCreate1(int(a1))
	}
	if trap == SYS_EPOLL_CTL {
		// Convert while still nosplit; see the note in cosmoHostIoctlDispatch.
		return emulatedEpollCtl(int(a1), int(a2), int(a3), unsafe.Pointer(a4))
	}
	if isEpollWaitTrap(trap) {
		return emulatedEpollWait(int(a1), unsafe.Pointer(a2), int(a3), int(a4))
	}
	return 0, 0, ENOSYS
}

func emulatedEpollCreate1(flags int) (uintptr, uintptr, Errno) {
	if flags&^EPOLL_CLOEXEC != 0 {
		return 0, 0, EINVAL
	}
	var p [2]int
	pipeFlags := 0
	if flags&EPOLL_CLOEXEC != 0 {
		pipeFlags |= O_CLOEXEC
	}
	if err := Pipe2(p[:], pipeFlags); err != nil {
		if errno, ok := err.(Errno); ok {
			return 0, 0, errno
		}
		return 0, 0, EINVAL
	}
	epfd := p[0]
	wakeFD := p[1]
	inst := &epollInstance{
		epfd:    epfd,
		wakeFD:  wakeFD,
		watches: make(map[int]epollWatch),
	}
	epollRegister(inst)
	return uintptr(epfd), 0, 0
}

func emulatedEpollCtl(epfd int, op int, fd int, eventPtr unsafe.Pointer) (uintptr, uintptr, Errno) {
	inst := epollLookup(epfd)
	if inst == nil || atomic.LoadUint32(&inst.closed) != 0 {
		return 0, 0, EBADF
	}
	if fd < 0 || fd == epfd {
		return 0, 0, EINVAL
	}

	inst.mu.Lock()
	defer inst.mu.Unlock()

	switch op {
	case EPOLL_CTL_ADD:
		if eventPtr == nil {
			return 0, 0, EINVAL
		}
		if _, ok := inst.watches[fd]; ok {
			return 0, 0, EEXIST
		}
		ev := *(*EpollEvent)(eventPtr)
		inst.watches[fd] = epollWatch{data: ev.Fd, events: ev.Events}
		return 0, 0, 0
	case EPOLL_CTL_DEL:
		if _, ok := inst.watches[fd]; !ok {
			return 0, 0, ENOENT
		}
		delete(inst.watches, fd)
		return 0, 0, 0
	case EPOLL_CTL_MOD:
		if eventPtr == nil {
			return 0, 0, EINVAL
		}
		if _, ok := inst.watches[fd]; !ok {
			return 0, 0, ENOENT
		}
		ev := *(*EpollEvent)(eventPtr)
		inst.watches[fd] = epollWatch{data: ev.Fd, events: ev.Events}
		return 0, 0, 0
	default:
		return 0, 0, EINVAL
	}
}

func emulatedEpollWait(epfd int, eventsPtr unsafe.Pointer, maxEvents int, timeoutMs int) (uintptr, uintptr, Errno) {
	inst := epollLookup(epfd)
	if inst == nil || atomic.LoadUint32(&inst.closed) != 0 {
		return 0, 0, EBADF
	}
	if eventsPtr == nil || maxEvents <= 0 {
		return 0, 0, EINVAL
	}
	if cosmoHostWindows() {
		return emulatedEpollWaitWindows(inst, eventsPtr, maxEvents, timeoutMs)
	}

	inst.mu.Lock()
	watches := make(map[int]epollWatch, len(inst.watches))
	for fd, watch := range inst.watches {
		watches[fd] = watch
	}
	inst.mu.Unlock()

	var readfds darwinFdSet
	var writefds darwinFdSet
	maxfd := epfd
	fdSet(&readfds, epfd)
	for fd, watch := range watches {
		if fd < 0 || fd >= FD_SETSIZE {
			return 0, 0, EINVAL
		}
		if watch.events&EPOLLIN != 0 {
			fdSet(&readfds, fd)
		}
		if watch.events&EPOLLOUT != 0 {
			fdSet(&writefds, fd)
		}
		if fd > maxfd {
			maxfd = fd
		}
	}

	remainingNs := int64(timeoutMs) * 1_000_000
	for {
		pollReadfds := readfds
		pollWritefds := writefds
		zeroTimeout := Timeval{}
		r0, _, errno := rawDarwinSelect(maxfd+1, &pollReadfds, &pollWritefds, nil, &zeroTimeout)
		if int64(r0) < 0 {
			return 0, 0, errno
		}
		if atomic.LoadUint32(&inst.closed) != 0 {
			return 0, 0, EBADF
		}
		if fdIsSet(&pollReadfds, epfd) {
			return 0, 0, 0
		}

		out := unsafe.Slice((*EpollEvent)(eventsPtr), maxEvents)
		n := 0
		for fd, watch := range watches {
			if n >= maxEvents {
				break
			}
			var revents uint32
			if watch.events&EPOLLIN != 0 && fdIsSet(&pollReadfds, fd) {
				revents |= EPOLLIN
			}
			if watch.events&EPOLLOUT != 0 && fdIsSet(&pollWritefds, fd) {
				revents |= EPOLLOUT
			}
			if revents == 0 {
				continue
			}
			out[n] = EpollEvent{Events: revents, Fd: watch.data}
			n++
		}
		if n > 0 {
			return uintptr(n), 0, 0
		}

		if timeoutMs == 0 {
			return 0, 0, 0
		}

		sleepNs := int64(epollPollInterval)
		if timeoutMs > 0 {
			if remainingNs <= 0 {
				return 0, 0, 0
			}
			if remainingNs < sleepNs {
				sleepNs = remainingNs
			}
			remainingNs -= sleepNs
		}

		if errno := darwinHostSleepNs(sleepNs); errno != 0 {
			return 0, 0, errno
		}
	}
}

func emulatedEpollWaitWindows(inst *epollInstance, eventsPtr unsafe.Pointer, maxEvents int, timeoutMs int) (uintptr, uintptr, Errno) {
	remainingNs := int64(timeoutMs) * 1_000_000
	for {
		if atomic.LoadUint32(&inst.closed) != 0 {
			return 0, 0, EBADF
		}
		inst.mu.Lock()
		watches := make(map[int]epollWatch, len(inst.watches))
		for fd, watch := range inst.watches {
			watches[fd] = watch
		}
		inst.mu.Unlock()

		out := unsafe.Slice((*EpollEvent)(eventsPtr), maxEvents)
		n := 0
		for fd, watch := range watches {
			if n >= maxEvents {
				break
			}
			var revents uint32
			if watch.events&EPOLLIN != 0 {
				if ready, errno, ok := cosmoHostPipeReadable(fd); ok {
					if errno != 0 {
						return 0, 0, errno
					}
					if ready {
						revents |= EPOLLIN
					}
				}
			}
			if watch.events&EPOLLOUT != 0 {
				revents |= EPOLLOUT
			}
			if revents == 0 {
				continue
			}
			out[n] = EpollEvent{Events: revents, Fd: watch.data}
			n++
		}
		if n > 0 {
			return uintptr(n), 0, 0
		}
		if timeoutMs == 0 {
			return 0, 0, 0
		}
		sleepNs := int64(epollPollInterval)
		if timeoutMs > 0 {
			if remainingNs <= 0 {
				return 0, 0, 0
			}
			if remainingNs < sleepNs {
				sleepNs = remainingNs
			}
			remainingNs -= sleepNs
		}
		if errno := cosmoHostSleepNs(sleepNs); errno != 0 {
			return 0, 0, errno
		}
	}
}

func fdSet(set *darwinFdSet, fd int) {
	set.Bits[fd/32] |= 1 << (uint(fd) % 32)
}

func fdIsSet(set *darwinFdSet, fd int) bool {
	return set.Bits[fd/32]&(1<<(uint(fd)%32)) != 0
}

func rawDarwinSelect(n int, r *darwinFdSet, w *darwinFdSet, e *darwinFdSet, timeout *Timeval) (uintptr, uintptr, Errno) {
	r0, r1, errno := cosmo.RawSyscallDarwin(
		darwinSYS_SELECT,
		uintptr(n),
		uintptr(unsafe.Pointer(r)),
		uintptr(unsafe.Pointer(w)),
		uintptr(unsafe.Pointer(e)),
		uintptr(unsafe.Pointer(timeout)),
		0,
	)
	if int64(r0) < 0 {
		return r0, r1, Errno(errno)
	}
	return r0, r1, 0
}

func rawDarwinNanosleep(ts *Timespec) Errno {
	return darwinHostSleepNs(ts.Sec*1_000_000_000 + ts.Nsec)
}
