// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

import (
	"internal/abi"
	"unsafe"
)

const (
	_RTLD_LAZY    = 0x1
	_RTLD_DEFAULT = ^uintptr(1)
)

type syslibCall2Args struct {
	fn uintptr
	a1 uintptr
	a2 uintptr
	r0 uintptr
}

type syslibCall3Args struct {
	fn uintptr
	a1 uintptr
	a2 uintptr
	a3 uintptr
	r0 uintptr
}

type syslibCall6Args struct {
	fn uintptr
	a1 uintptr
	a2 uintptr
	a3 uintptr
	a4 uintptr
	a5 uintptr
	a6 uintptr
	r0 uintptr
}

func syslib_call2_trampoline()
func syslib_call3_trampoline()
func syslib_call6_trampoline()

var cosmoTLSKey pthreadkey
var cosmoDarwinPosixSpawnFn uintptr
var cosmoDarwinPosixSpawnFileActionsInitFn uintptr
var cosmoDarwinPosixSpawnFileActionsDestroyFn uintptr
var cosmoDarwinPosixSpawnFileActionsAddcloseFn uintptr
var cosmoDarwinPosixSpawnFileActionsAdddup2Fn uintptr
var cosmoDarwinPosixSpawnFileActionsAddchdirNPFn uintptr
var cosmoDarwinGosmoPosixSpawnFn uintptr
var cosmoDarwinDlsymFn uintptr
var cosmoDarwinErrnoFn uintptr

//go:nosplit
func syslibCall2(fn, a1, a2 uintptr) uintptr {
	call := syslibCall2Args{fn: fn, a1: a1, a2: a2}
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(syslib_call2_trampoline)), unsafe.Pointer(&call))
	return call.r0
}

//go:nosplit
func syslibCall3(fn, a1, a2, a3 uintptr) uintptr {
	call := syslibCall3Args{fn: fn, a1: a1, a2: a2, a3: a3}
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(syslib_call3_trampoline)), unsafe.Pointer(&call))
	return call.r0
}

//go:nosplit
func syslibCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr {
	call := syslibCall6Args{fn: fn, a1: a1, a2: a2, a3: a3, a4: a4, a5: a5, a6: a6}
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(syslib_call6_trampoline)), unsafe.Pointer(&call))
	return call.r0
}

//go:nosplit
func cosmoDarwinResolveSymbol(name *byte) uintptr {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.dlsym == 0 {
		return 0
	}
	return syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(name)))
}

//go:linkname syscall_cosmoDarwinPosixSpawnAddr syscall.cosmoDarwinPosixSpawnAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnAddr() uintptr {
	return cosmoDarwinPosixSpawnFn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsInitAddr syscall.cosmoDarwinPosixSpawnFileActionsInitAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsInitAddr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsInitFn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsDestroyAddr syscall.cosmoDarwinPosixSpawnFileActionsDestroyAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsDestroyAddr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsDestroyFn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsAddcloseAddr syscall.cosmoDarwinPosixSpawnFileActionsAddcloseAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsAddcloseAddr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsAddcloseFn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsAdddup2Addr syscall.cosmoDarwinPosixSpawnFileActionsAdddup2Addr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsAdddup2Addr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsAdddup2Fn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr syscall.cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsAddchdirNPFn
}

//go:linkname syscall_cosmoDarwinSpawnReqAddr syscall.cosmoDarwinSpawnReqAddr
//go:nosplit
func syscall_cosmoDarwinSpawnReqAddr() uintptr {
	return cosmoDarwinGosmoPosixSpawnFn
}

//go:linkname syscall_cosmoDarwinDlsymAddr syscall.cosmoDarwinDlsymAddr
//go:nosplit
func syscall_cosmoDarwinDlsymAddr() uintptr {
	return cosmoDarwinDlsymFn
}

//go:linkname syscall_cosmoDarwinCall2 syscall.cosmoDarwinCall2
//go:nosplit
func syscall_cosmoDarwinCall2(fn, a1, a2 uintptr) uintptr {
	return syslibCall2(fn, a1, a2)
}

//go:linkname syscall_cosmoDarwinCall3 syscall.cosmoDarwinCall3
//go:nosplit
func syscall_cosmoDarwinCall3(fn, a1, a2, a3 uintptr) uintptr {
	return syslibCall3(fn, a1, a2, a3)
}

//go:linkname syscall_cosmoDarwinCall6 syscall.cosmoDarwinCall6
//go:nosplit
func syscall_cosmoDarwinCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr {
	return syslibCall6(fn, a1, a2, a3, a4, a5, a6)
}

func cosmoDarwinCallErrnoRet(r0 uintptr) (uintptr, uintptr) {
	if int64(r0) >= 0 {
		return r0, 0
	}
	if cosmoDarwinErrnoFn == 0 {
		return 0, _EINVAL
	}
	p := syslibCall2(cosmoDarwinErrnoFn, 0, 0)
	if p == 0 {
		return 0, _EINVAL
	}
	errno := *(*int32)(unsafe.Pointer(p))
	if errno == 0 {
		return 0, _EINVAL
	}
	return 0, uintptr(errno)
}

//go:linkname syscall_cosmoDarwinCallErrno2 syscall.cosmoDarwinCallErrno2
//go:nosplit
func syscall_cosmoDarwinCallErrno2(fn, a1, a2 uintptr) (uintptr, uintptr) {
	return cosmoDarwinCallErrnoRet(syslibCall2(fn, a1, a2))
}

//go:linkname syscall_cosmoDarwinCallErrno3 syscall.cosmoDarwinCallErrno3
//go:nosplit
func syscall_cosmoDarwinCallErrno3(fn, a1, a2, a3 uintptr) (uintptr, uintptr) {
	return cosmoDarwinCallErrnoRet(syslibCall3(fn, a1, a2, a3))
}

//go:linkname syscall_cosmoDarwinCallErrno6 syscall.cosmoDarwinCallErrno6
//go:nosplit
func syscall_cosmoDarwinCallErrno6(fn, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr) {
	return cosmoDarwinCallErrnoRet(syslibCall6(fn, a1, a2, a3, a4, a5, a6))
}
