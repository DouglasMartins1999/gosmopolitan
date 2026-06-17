// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

const (
	cosmoDarwinNoteLocked     uintptr = 1
	darwinDispatchTimeForever         = ^uintptr(0)
)

var sigNoteRead, sigNoteWrite int32
var cosmoDarwinHWNCPU = [...]byte{'h', 'w', '.', 'n', 'c', 'p', 'u', 0}

// pthread function pointers resolved via dlsym
var (
	pthreadMutexInitFn               uintptr
	pthreadMutexLockFn               uintptr
	pthreadMutexUnlockFn             uintptr
	pthreadCondInitFn                uintptr
	pthreadCondWaitFn                uintptr
	pthreadCondTimedwaitRelativeNpFn uintptr
	pthreadCondSignalFn              uintptr
	pthreadMutexDestroyFn            uintptr
	pthreadCondDestroyFn             uintptr
)

var (
	pthreadMutexInitName               = []byte("pthread_mutex_init\x00")
	pthreadMutexLockName               = []byte("pthread_mutex_lock\x00")
	pthreadMutexUnlockName             = []byte("pthread_mutex_unlock\x00")
	pthreadCondInitName                = []byte("pthread_cond_init\x00")
	pthreadCondWaitName                = []byte("pthread_cond_wait\x00")
	pthreadCondTimedwaitRelativeNpName = []byte("pthread_cond_timedwait_relative_np\x00")
	pthreadCondSignalName              = []byte("pthread_cond_signal\x00")
	pthreadMutexDestroyName            = []byte("pthread_mutex_destroy\x00")
	pthreadCondDestroyName             = []byte("pthread_cond_destroy\x00")
)

//go:nosplit
func cosmoDarwinResolvePthreadFns() {
	if !cosmoIsDarwin() {
		return
	}
	syslib := (*cosmoSyslib)(unsafe.Pointer(CosmoSyslib()))
	if syslib == nil || syslib.dlsym == 0 {
		return
	}
	pthreadMutexInitFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadMutexInitName[0])))
	pthreadMutexLockFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadMutexLockName[0])))
	pthreadMutexUnlockFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadMutexUnlockName[0])))
	pthreadCondInitFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondInitName[0])))
	pthreadCondWaitFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondWaitName[0])))
	pthreadCondTimedwaitRelativeNpFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondTimedwaitRelativeNpName[0])))
	pthreadCondSignalFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondSignalName[0])))
	pthreadMutexDestroyFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadMutexDestroyName[0])))
	pthreadCondDestroyFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondDestroyName[0])))
}

//go:nosplit
func runtimeCosmoUsesDarwinSync() bool {
	return cosmoIsDarwin()
}

//go:nosplit
func cosmoDarwinSemacreate(mp *m) {
	if mp.initialized {
		return
	}
	// Create a pipe for this M's semaphore
	// Pipe is async-signal-safe and works regardless of which thread receives signals
	r, w, errno := pipe2(_O_CLOEXEC)
	if errno != 0 {
		throw("pipe2 failed in semacreate")
	}
	mp.darwinPipeRead = r
	mp.darwinPipeWrite = w
	// Keep both ends non-blocking so semasleep never depends on toggling
	// descriptor state while another M is concurrently issuing wakeups.
	fcntl(r, _F_SETFL, _O_NONBLOCK)
	// Make write end non-blocking
	fcntl(w, _F_SETFL, _O_NONBLOCK)
	mp.darwinSemaCount = 0
	mp.initialized = true
}

//go:nosplit
func cosmoDarwinSemasleep(ns int64) int32 {
	gp := getg()
	mp := gp.m
	if gp == mp.gsignal {
		// On signal stack, use a simple busy-wait with nanosleep
		// This is safe because we're only called from signal handlers
		// for very short sleeps
		if ns >= 0 {
			var ts timespec
			ts.setNsec(ns)
			syslib := (*cosmoSyslib)(unsafe.Pointer(CosmoSyslib()))
			if syslib != nil && syslib.nanosleep != 0 {
				syslibCall2(syslib.nanosleep, uintptr(unsafe.Pointer(&ts)), 0)
			}
		}
		return 0
	}
	cosmoDarwinSemacreate(mp)

	// Fast path: check if already signaled
	if mp.darwinSemaCount > 0 {
		var b byte
		n := read(mp.darwinPipeRead, noescape(unsafe.Pointer(&b)), 1)
		if n > 0 {
			mp.darwinSemaCount--
			return 0
		}
		mp.darwinSemaCount = 0
	}

	// Use read on pipe with short timeouts
	// This is interruptible by signals and works regardless of which thread receives the signal
	var deadline int64
	if ns >= 0 {
		deadline = nanotime() + ns
	}

	const chunk = 10e6 // 10ms
	for {
		// Check again before sleeping
		if mp.darwinSemaCount > 0 {
			mp.darwinSemaCount--
			return 0
		}

		var timeout int64
		if ns >= 0 {
			remaining := deadline - nanotime()
			if remaining <= 0 {
				return -1
			}
			if remaining < chunk {
				timeout = remaining
			} else {
				timeout = chunk
			}
		} else {
			timeout = chunk
		}

		// Try to read
		var b byte
		n := read(mp.darwinPipeRead, noescape(unsafe.Pointer(&b)), 1)

		if n > 0 {
			// Data available
			if mp.darwinSemaCount > 0 {
				mp.darwinSemaCount--
			}
			return 0
		}

		// Sleep for timeout using nanosleep
		var ts timespec
		ts.setNsec(timeout)
		syslib := (*cosmoSyslib)(unsafe.Pointer(CosmoSyslib()))
		if syslib != nil && syslib.nanosleep != 0 {
			syslibCall2(syslib.nanosleep, uintptr(unsafe.Pointer(&ts)), 0)
		}

		// Check if timed out
		if ns >= 0 && nanotime() >= deadline {
			return -1
		}
		if ns < 0 {
			continue
		}
	}
}

//go:nosplit
func cosmoDarwinSemawakeup(mp *m) {
	if gp := getg(); gp == gp.m.gsignal {
		throw("semawakeup on Darwin signal stack")
	}
	cosmoDarwinSemacreate(mp)

	mp.darwinSemaCount++
	// Write to pipe to wake up the sleeping thread
	var b byte
	write(uintptr(mp.darwinPipeWrite), noescape(unsafe.Pointer(&b)), 1)
}

// waitProcessExit uses kqueue with EVFILT_PROC to wait for a process to exit.
// This is a workaround for Cosmopolitan's wait4 not waking up when a child
// process dies if the kill comes from a different thread.
//
//go:nosplit
func waitProcessExit(pid int32) int32 {
	// Create kqueue
	kq := kqueue()
	if kq < 0 {
		return -1
	}

	// Register for process exit
	var ev keventt
	*(*int32)(unsafe.Pointer(&ev.ident)) = pid
	ev.filter = _EVFILT_PROC
	ev.flags = _EV_ADD | _EV_ENABLE
	ev.fflags = _NOTE_EXIT

	n := kevent(kq, &ev, 1, nil, 0, nil)
	if n < 0 {
		closefd(kq)
		return -1
	}

	// Wait for the process to exit
	n = kevent(kq, nil, 0, &ev, 1, nil)
	closefd(kq)
	if n < 0 {
		return -1
	}
	return 0
}

func cosmoDarwinNotewakeup(n *note) {
	var v uintptr
	for {
		v = atomic.Loaduintptr(&n.key)
		if atomic.Casuintptr(&n.key, v, cosmoDarwinNoteLocked) {
			break
		}
	}
	switch {
	case v == 0:
	case v == cosmoDarwinNoteLocked:
		throw("notewakeup - double wakeup")
	default:
		cosmoDarwinSemawakeup((*m)(unsafe.Pointer(v)))
	}
}

func cosmoDarwinNotesleep(n *note) {
	gp := getg()
	if gp != gp.m.g0 {
		throw("notesleep not on g0")
	}
	cosmoDarwinSemacreate(gp.m)
	waitm := uintptr(unsafe.Pointer(gp.m))
	if !atomic.Casuintptr(&n.key, 0, waitm) {
		if n.key != cosmoDarwinNoteLocked {
			throw("notesleep - waitm out of sync")
		}
		return
	}
	gp.m.blocked = true
	if *cgo_yield == nil {
		for atomic.Loaduintptr(&n.key) == waitm {
			cosmoDarwinSemasleep(-1)
		}
	} else {
		const ns = 10e6
		for atomic.Loaduintptr(&n.key) == waitm {
			cosmoDarwinSemasleep(ns)
			asmcgocall(*cgo_yield, nil)
		}
	}
	gp.m.blocked = false
}

//go:nosplit
//go:nowritebarrier
func cosmoDarwinNotetsleepInternal(n *note, ns int64) bool {
	gp := getg()
	waitm := uintptr(unsafe.Pointer(gp.m))
	if !atomic.Casuintptr(&n.key, 0, waitm) {
		if n.key != cosmoDarwinNoteLocked {
			throw("notetsleep - waitm out of sync")
		}
		return true
	}
	if ns < 0 {
		gp.m.blocked = true
		if *cgo_yield == nil {
			for atomic.Loaduintptr(&n.key) == waitm {
				cosmoDarwinSemasleep(-1)
			}
		} else {
			const ns = 10e6
			for atomic.Loaduintptr(&n.key) == waitm {
				cosmoDarwinSemasleep(ns)
				asmcgocall(*cgo_yield, nil)
			}
		}
		gp.m.blocked = false
		return true
	}

	deadline := nanotime() + ns
	for {
		gp.m.blocked = true
		if *cgo_yield != nil && ns > 10e6 {
			ns = 10e6
		}
		if cosmoDarwinSemasleep(ns) >= 0 {
			if atomic.Loaduintptr(&n.key) == waitm {
				gp.m.blocked = false
				ns = deadline - nanotime()
				if ns <= 0 {
					break
				}
				continue
			}
			gp.m.blocked = false
			return true
		}
		if *cgo_yield != nil {
			asmcgocall(*cgo_yield, nil)
		}
		gp.m.blocked = false
		ns = deadline - nanotime()
		if ns <= 0 {
			break
		}
	}
	for {
		v := atomic.Loaduintptr(&n.key)
		switch v {
		case waitm:
			if atomic.Casuintptr(&n.key, v, 0) {
				return false
			}
		case cosmoDarwinNoteLocked:
			gp.m.blocked = true
			if cosmoDarwinSemasleep(-1) < 0 {
				throw("runtime: unable to acquire - semaphore out of sync")
			}
			gp.m.blocked = false
			return true
		default:
			throw("runtime: unexpected waitm - semaphore out of sync")
		}
	}
}

func sigNoteSetup(*note) {
	if !cosmoIsDarwin() {
		throw("sigNoteSetup")
	}
	if sigNoteRead != 0 || sigNoteWrite != 0 {
		throw("duplicate sigNoteSetup")
	}
	var errno int32
	sigNoteRead, sigNoteWrite, errno = pipe2(0)
	if errno != 0 {
		throw("pipe failed")
	}
	closeonexec(sigNoteRead)
	closeonexec(sigNoteWrite)
}

func sigNoteWakeup(*note) {
	var b byte
	write(uintptr(sigNoteWrite), noescape(unsafe.Pointer(&b)), 1)
}

func sigNoteSleep(*note) {
	for {
		var b byte
		entersyscallblock()
		n := read(sigNoteRead, noescape(unsafe.Pointer(&b)), 1)
		exitsyscall()
		if n != -_EINTR {
			return
		}
	}
}
