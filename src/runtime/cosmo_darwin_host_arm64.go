// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

const (
	cosmoDarwinNoteLocked        uintptr = 1
	darwinDispatchTimeForever            = ^uintptr(0)
)

var sigNoteRead, sigNoteWrite int32
var cosmoDarwinHWNCPU = [...]byte{'h', 'w', '.', 'n', 'c', 'p', 'u', 0}

//go:nosplit
func runtimeCosmoUsesDarwinSync() bool {
	return cosmoIsDarwin()
}

//go:nosplit
func cosmoDarwinCPUCount() int32 {
	ret, out := sysctlbynameInt32DarwinHost(&cosmoDarwinHWNCPU[0])
	if ret >= 0 && out > 0 {
		return out
	}
	return 0
}

//go:nosplit
func cosmoDarwinSemacreate(mp *m) {
	if mp.initialized {
		return
	}
	sema := dispatch_semaphore_create(0)
	if sema == nil {
		throw("dispatch_semaphore_create")
	}
	atomic.StorepNoWB(unsafe.Pointer(&mp.waitsemaSema), sema)
	mp.initialized = true
}

//go:nosplit
func cosmoDarwinSemasleep(ns int64) int32 {
	gp := getg()
	mp := gp.m
	if gp == mp.gsignal {
		throw("semasleep on Darwin signal stack")
	}
	if ns >= 0 {
		timeout := dispatch_walltime(ns)
		if dispatch_semaphore_wait(mp.waitsemaSema, timeout) != 0 {
			return -1
		}
		return 0
	}
	// For infinite sleeps, use short timeouts so that signals can be
	// delivered between chunks.  dispatch_semaphore_wait with an infinite
	// timeout is not interrupted by POSIX signals, which causes the Go
	// runtime to miss scheduler wakeups (e.g. after SIGCHLD).
	const chunk = 10e6 // 10ms
	for {
		timeout := dispatch_walltime(chunk)
		if dispatch_semaphore_wait(mp.waitsemaSema, timeout) == 0 {
			return 0
		}
	}
}

//go:nosplit
func cosmoDarwinSemawakeup(mp *m) {
	if gp := getg(); gp == gp.m.gsignal {
		throw("semawakeup on Darwin signal stack")
	}
	dispatch_semaphore_signal(mp.waitsemaSema)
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
	if !atomic.Casuintptr(&n.key, 0, uintptr(unsafe.Pointer(gp.m))) {
		if n.key != cosmoDarwinNoteLocked {
			throw("notesleep - waitm out of sync")
		}
		return
	}
	gp.m.blocked = true
	if *cgo_yield == nil {
		cosmoDarwinSemasleep(-1)
	} else {
		const ns = 10e6
		for atomic.Loaduintptr(&n.key) == 0 {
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
	if !atomic.Casuintptr(&n.key, 0, uintptr(unsafe.Pointer(gp.m))) {
		if n.key != cosmoDarwinNoteLocked {
			throw("notetsleep - waitm out of sync")
		}
		return true
	}
	if ns < 0 {
		gp.m.blocked = true
		if *cgo_yield == nil {
			cosmoDarwinSemasleep(-1)
		} else {
			const ns = 10e6
			for cosmoDarwinSemasleep(ns) < 0 {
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
		case uintptr(unsafe.Pointer(gp.m)):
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
