// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package syscall

import (
	"sync"
	"unsafe"
)

func cosmoDarwinCall2(fn, a1, a2 uintptr) uintptr

func cosmoDarwinCall3(fn, a1, a2, a3 uintptr) uintptr

func cosmoDarwinCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr

func darwinHostCall2(fn, a1, a2 uintptr) uintptr

func cosmoDarwinPosixSpawnAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsInitAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsDestroyAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsAddcloseAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsAdddup2Addr() uintptr
func cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsSize() uintptr
func cosmoDarwinSpawnReqAddr() uintptr

var (
	darwinProcOnce                   sync.Once
	darwinSpawnReqFn                 uintptr
	darwinPosixSpawnFn               uintptr
	darwinPosixSpawnActionsInitFn    uintptr
	darwinPosixSpawnActionsDestroyFn uintptr
	darwinPosixSpawnAddcloseFn       uintptr
	darwinPosixSpawnAdddup2Fn        uintptr
	darwinPosixSpawnAddchdirNPFn     uintptr
	darwinPosixSpawnActionsSize      uintptr
)

func darwinHostSymbolUsable(fn uintptr) bool {
	return fn > 0x10000
}

func initDarwinHostSymbols() {
	darwinProcOnce.Do(func() {
		darwinSpawnReqFn = cosmoDarwinSpawnReqAddr()
		darwinPosixSpawnFn = cosmoDarwinPosixSpawnAddr()
		darwinPosixSpawnActionsInitFn = cosmoDarwinPosixSpawnFileActionsInitAddr()
		darwinPosixSpawnActionsDestroyFn = cosmoDarwinPosixSpawnFileActionsDestroyAddr()
		darwinPosixSpawnAddcloseFn = cosmoDarwinPosixSpawnFileActionsAddcloseAddr()
		darwinPosixSpawnAdddup2Fn = cosmoDarwinPosixSpawnFileActionsAdddup2Addr()
		darwinPosixSpawnAddchdirNPFn = cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr()
		darwinPosixSpawnActionsSize = cosmoDarwinPosixSpawnFileActionsSize()
	})
}

func cosmoDarwinPosixSpawnAvailable() bool {
	if !CosmoDarwinHost() {
		return false
	}
	initDarwinHostSymbols()
	return darwinHostSymbolUsable(darwinSpawnReqFn) ||
		(darwinHostSymbolUsable(darwinPosixSpawnFn) &&
			darwinHostSymbolUsable(darwinPosixSpawnActionsInitFn) &&
			darwinHostSymbolUsable(darwinPosixSpawnActionsDestroyFn) &&
			darwinHostSymbolUsable(darwinPosixSpawnAddcloseFn) &&
			darwinHostSymbolUsable(darwinPosixSpawnAdddup2Fn) &&
			darwinPosixSpawnActionsSize != 0)
}

func darwinErrnoToCosmo(errno Errno) Errno {
	switch errno {
	case 35:
		return EAGAIN
	case 36:
		return EINPROGRESS
	case 37:
		return EALREADY
	case 43:
		return EPROTONOSUPPORT
	case 45:
		return EOPNOTSUPP
	case 48:
		return EADDRINUSE
	case 49:
		return EADDRNOTAVAIL
	case 53:
		return ECONNABORTED
	case 54:
		return ECONNRESET
	case 56:
		return EISCONN
	case 57:
		return ENOTCONN
	case 60:
		return ETIMEDOUT
	case 61:
		return ECONNREFUSED
	case 62:
		return ELOOP
	case 63:
		return ENAMETOOLONG
	}
	return errno
}

func darwinHostErrno(ret uintptr) Errno {
	return darwinErrnoToCosmo(Errno(ret))
}

func darwinSpawnFileActionsInit(actions unsafe.Pointer) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnActionsInitFn, uintptr(actions), 0))
}

func darwinSpawnFileActionsDestroy(actions unsafe.Pointer) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnActionsDestroyFn, uintptr(actions), 0))
}

func darwinSpawnFileActionsAddclose(actions unsafe.Pointer, fd int) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnAddcloseFn, uintptr(actions), uintptr(fd)))
}

func darwinSpawnFileActionsAdddup2(actions unsafe.Pointer, from, to int) Errno {
	return darwinHostErrno(cosmoDarwinCall3(darwinPosixSpawnAdddup2Fn, uintptr(actions), uintptr(from), uintptr(to)))
}

func darwinSpawnFileActionsAddchdirNP(actions unsafe.Pointer, path *byte) Errno {
	if darwinPosixSpawnAddchdirNPFn == 0 {
		return ENOSYS
	}
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnAddchdirNPFn, uintptr(actions), uintptr(unsafe.Pointer(path))))
}

func darwinPosixSpawn(pid *int32, path *byte, actions unsafe.Pointer, argv, envp **byte) Errno {
	return darwinHostErrno(cosmoDarwinCall6(
		darwinPosixSpawnFn,
		uintptr(unsafe.Pointer(pid)),
		uintptr(unsafe.Pointer(path)),
		uintptr(actions),
		0,
		uintptr(unsafe.Pointer(argv)),
		uintptr(unsafe.Pointer(envp)),
	))
}

type darwinSpawnReq struct {
	pid  uintptr
	path uintptr
	fds  uintptr
	nfds uintptr
	dir  uintptr
	argv uintptr
	envp uintptr
}

func darwinSpawnReqCall(req *darwinSpawnReq) Errno {
	return darwinHostErrno(darwinHostCall2(darwinSpawnReqFn, uintptr(unsafe.Pointer(req)), 0))
}

func ExecutablePathDarwinHost() (string, error) {
	return "", ENOSYS
}
