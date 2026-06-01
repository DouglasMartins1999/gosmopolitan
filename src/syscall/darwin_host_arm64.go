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

func cosmoDarwinPosixSpawnAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsInitAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsDestroyAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsAddcloseAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsAdddup2Addr() uintptr
func cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr() uintptr
func cosmoDarwinNSGetExecutablePathAddr() uintptr

var (
	darwinProcOnce                   sync.Once
	darwinPosixSpawnFn               uintptr
	darwinPosixSpawnActionsInitFn    uintptr
	darwinPosixSpawnActionsDestroyFn uintptr
	darwinPosixSpawnAddcloseFn       uintptr
	darwinPosixSpawnAdddup2Fn        uintptr
	darwinPosixSpawnAddchdirNPFn     uintptr
	darwinNSGetExecutablePathFn      uintptr
)

func darwinHostSymbolUsable(fn uintptr) bool {
	return fn > 0x10000
}

func initDarwinHostSymbols() {
	darwinProcOnce.Do(func() {
		darwinPosixSpawnFn = cosmoDarwinPosixSpawnAddr()
		darwinPosixSpawnActionsInitFn = cosmoDarwinPosixSpawnFileActionsInitAddr()
		darwinPosixSpawnActionsDestroyFn = cosmoDarwinPosixSpawnFileActionsDestroyAddr()
		darwinPosixSpawnAddcloseFn = cosmoDarwinPosixSpawnFileActionsAddcloseAddr()
		darwinPosixSpawnAdddup2Fn = cosmoDarwinPosixSpawnFileActionsAdddup2Addr()
		darwinPosixSpawnAddchdirNPFn = cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr()
		darwinNSGetExecutablePathFn = cosmoDarwinNSGetExecutablePathAddr()
	})
}

func cosmoDarwinPosixSpawnAvailable() bool {
	return false
}

func darwinHostExecutablePathAvailable() bool {
	if !CosmoDarwinHost() {
		return false
	}
	initDarwinHostSymbols()
	return darwinHostSymbolUsable(darwinNSGetExecutablePathFn)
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

type darwinSpawnFileActions uintptr

func darwinSpawnFileActionsInit(actions *darwinSpawnFileActions) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnActionsInitFn, uintptr(unsafe.Pointer(actions)), 0))
}

func darwinSpawnFileActionsDestroy(actions *darwinSpawnFileActions) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnActionsDestroyFn, uintptr(unsafe.Pointer(actions)), 0))
}

func darwinSpawnFileActionsAddclose(actions *darwinSpawnFileActions, fd int) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnAddcloseFn, uintptr(unsafe.Pointer(actions)), uintptr(fd)))
}

func darwinSpawnFileActionsAdddup2(actions *darwinSpawnFileActions, from, to int) Errno {
	return darwinHostErrno(cosmoDarwinCall3(darwinPosixSpawnAdddup2Fn, uintptr(unsafe.Pointer(actions)), uintptr(from), uintptr(to)))
}

func darwinSpawnFileActionsAddchdirNP(actions *darwinSpawnFileActions, path *byte) Errno {
	if darwinPosixSpawnAddchdirNPFn == 0 {
		return ENOSYS
	}
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnAddchdirNPFn, uintptr(unsafe.Pointer(actions)), uintptr(unsafe.Pointer(path))))
}

func darwinPosixSpawn(pid *int32, path *byte, actions *darwinSpawnFileActions, argv, envp **byte) Errno {
	return darwinHostErrno(cosmoDarwinCall6(
		darwinPosixSpawnFn,
		uintptr(unsafe.Pointer(pid)),
		uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(actions)),
		0,
		uintptr(unsafe.Pointer(argv)),
		uintptr(unsafe.Pointer(envp)),
	))
}

func ExecutablePathDarwinHost() (string, error) {
	if !darwinHostExecutablePathAvailable() {
		return "", ENOSYS
	}
	size := uint32(1024)
	for tries := 0; tries < 4; tries++ {
		buf := make([]byte, size)
		ret := int32(cosmoDarwinCall2(
			darwinNSGetExecutablePathFn,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(unsafe.Pointer(&size)),
		))
		if ret == 0 {
			n := 0
			for n < len(buf) && buf[n] != 0 {
				n++
			}
			return string(buf[:n]), nil
		}
		if size == 0 {
			size = uint32(len(buf) * 2)
		}
	}
	return "", ENAMETOOLONG
}
