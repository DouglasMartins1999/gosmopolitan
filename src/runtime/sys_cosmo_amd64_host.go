// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

import "unsafe"

const (
	darwinSAOnStack = 0x1
	darwinSARestart = 0x2
	darwinSASigInfo = 0x40

	darwinULCompareAndWait = 0x00000001
	darwinULWakeAll        = 0x00000100
)

type darwinUsigactiont struct {
	__sigaction_u [8]byte
	sa_mask       uint32
	sa_flags      int32
}

//go:noescape
func pthreadSigmaskDarwinHost(how int32, new, old *uint32) int32

//go:noescape
func sigactionDarwinHost(sig uint32, new, old *darwinUsigactiont) int32

// Darwin __ulock_wait / __ulock_wake (Mach traps for futex-like semantics).
//
//go:noescape
func ulock_wait(flags uint32, addr unsafe.Pointer, val uint32)

//go:noescape
func ulock_wake(flags uint32, addr unsafe.Pointer)

//go:noescape
func dispatch_semaphore_create(value int64) unsafe.Pointer

//go:noescape
func dispatch_semaphore_wait(sema unsafe.Pointer, timeout uintptr) int32

//go:noescape
func dispatch_semaphore_signal(sema unsafe.Pointer) int32

//go:noescape
func dispatch_release(sema unsafe.Pointer)

//go:noescape
func dispatch_walltime(delta int64) uintptr

func sysctlbynameInt32DarwinHost(name *byte) (ret int32, out int32) {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.sysctlbyname == 0 {
		return -_ENOSYS, 0
	}
	var size uintptr = 4
	out = 0
	ret = int32(syslibCall6(
		syslib.sysctlbyname,
		uintptr(unsafe.Pointer(name)),
		uintptr(unsafe.Pointer(&out)),
		uintptr(unsafe.Pointer(&size)),
		0,
		0,
		0,
	))
	return ret, out
}

// Darwin thread entry point (called by pthread_create).
func darwinThreadEntry()

// Darwin pthread_create wrapper for newosproc.
//
//go:noescape
func pthread_create_trampoline(mp unsafe.Pointer) int32

//go:nosplit
func cosmoSigactionToDarwin(dst *darwinUsigactiont, src *sigactiont) {
	*(*uintptr)(unsafe.Pointer(&dst.__sigaction_u[0])) = src.sa_handler
	dst.sa_mask = sigsetCosmoToDarwin(uint32(src.sa_mask))
	var flags int32
	if src.sa_flags&_SA_ONSTACK != 0 {
		flags |= darwinSAOnStack
	}
	if src.sa_flags&_SA_RESTART != 0 {
		flags |= darwinSARestart
	}
	if src.sa_flags&_SA_SIGINFO != 0 {
		flags |= darwinSASigInfo
	}
	dst.sa_flags = flags
}

//go:nosplit
func cosmoSigactionFromDarwin(dst *sigactiont, src *darwinUsigactiont) {
	dst.sa_handler = *(*uintptr)(unsafe.Pointer(&src.__sigaction_u[0]))
	dst.sa_restorer = 0
	dst.sa_mask = uint64(sigsetDarwinToCosmo(src.sa_mask))
	var flags uint64
	if src.sa_flags&darwinSAOnStack != 0 {
		flags |= _SA_ONSTACK
	}
	if src.sa_flags&darwinSARestart != 0 {
		flags |= _SA_RESTART
	}
	if src.sa_flags&darwinSASigInfo != 0 {
		flags |= _SA_SIGINFO
	}
	dst.sa_flags = flags
}
