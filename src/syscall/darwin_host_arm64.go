// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package syscall

import (
	"sync"
	"unsafe"

	"internal/runtime/syscall/cosmo"
)

func cosmoDarwinCall2(fn, a1, a2 uintptr) uintptr

func cosmoDarwinCall3(fn, a1, a2, a3 uintptr) uintptr

func cosmoDarwinCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr
func cosmoDarwinCallErrno2(fn, a1, a2 uintptr) (uintptr, uintptr)
func cosmoDarwinCallErrno3(fn, a1, a2, a3 uintptr) (uintptr, uintptr)
func cosmoDarwinCallErrno6(fn, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr)

func darwinHostCall2(fn, a1, a2 uintptr) uintptr

func cosmoDarwinPosixSpawnAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsInitAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsDestroyAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsAddcloseAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsAdddup2Addr() uintptr
func cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr() uintptr
func cosmoDarwinPosixSpawnFileActionsSize() uintptr
func cosmoDarwinSpawnReqAddr() uintptr
func cosmoDarwinDlsymAddr() uintptr

var (
	darwinProcOnce                   sync.Once
	darwinOptionalOnce               sync.Once
	darwinSpawnReqFn                 uintptr
	darwinPosixSpawnFn               uintptr
	darwinPosixSpawnActionsInitFn    uintptr
	darwinPosixSpawnActionsDestroyFn uintptr
	darwinPosixSpawnAddcloseFn       uintptr
	darwinPosixSpawnAdddup2Fn        uintptr
	darwinPosixSpawnAddchdirNPFn     uintptr
	darwinPosixSpawnActionsSize      uintptr
	darwinPosixSpawnAttrInitFn       uintptr
	darwinPosixSpawnAttrDestroyFn    uintptr
	darwinPosixSpawnAttrSetflagsFn   uintptr
	darwinPosixSpawnAttrSetpgroupFn  uintptr
	darwinPosixSpawnAttrSize         uintptr
	darwinDlsymFn                    uintptr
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
		darwinDlsymFn = cosmoDarwinDlsymAddr()
	})
}

func initDarwinHostOptionalSymbols() {
	initDarwinHostSymbols()
	darwinOptionalOnce.Do(func() {
		if !darwinHostSymbolUsable(darwinDlsymFn) {
			return
		}
		darwinPosixSpawnAttrInitFn = cosmoDarwinCall2(darwinDlsymFn, ^uintptr(1), uintptr(unsafe.Pointer(&darwinPosixSpawnAttrInitName[0])))
		darwinPosixSpawnAttrDestroyFn = cosmoDarwinCall2(darwinDlsymFn, ^uintptr(1), uintptr(unsafe.Pointer(&darwinPosixSpawnAttrDestroyName[0])))
		darwinPosixSpawnAttrSetflagsFn = cosmoDarwinCall2(darwinDlsymFn, ^uintptr(1), uintptr(unsafe.Pointer(&darwinPosixSpawnAttrSetflagsName[0])))
		darwinPosixSpawnAttrSetpgroupFn = cosmoDarwinCall2(darwinDlsymFn, ^uintptr(1), uintptr(unsafe.Pointer(&darwinPosixSpawnAttrSetpgroupName[0])))
		darwinPosixSpawnAttrSize = unsafe.Sizeof(uintptr(0))
	})
}

var (
	darwinPosixSpawnAttrInitName      = []byte("posix_spawnattr_init\x00")
	darwinPosixSpawnAttrDestroyName   = []byte("posix_spawnattr_destroy\x00")
	darwinPosixSpawnAttrSetflagsName  = []byte("posix_spawnattr_setflags\x00")
	darwinPosixSpawnAttrSetpgroupName = []byte("posix_spawnattr_setpgroup\x00")
)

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

func darwinHostErrno(ret uintptr) Errno {
	return darwinErrnoToCosmo(Errno(ret))
}

func darwinHostCallErrno2(fn, a1, a2 uintptr) (uintptr, Errno) {
	r0, errno := cosmoDarwinCallErrno2(fn, a1, a2)
	return r0, darwinErrnoToCosmo(Errno(errno))
}

func darwinHostCallErrno3(fn, a1, a2, a3 uintptr) (uintptr, Errno) {
	r0, errno := cosmoDarwinCallErrno3(fn, a1, a2, a3)
	return r0, darwinErrnoToCosmo(Errno(errno))
}

func darwinHostCallErrno6(fn, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, Errno) {
	r0, errno := cosmoDarwinCallErrno6(fn, a1, a2, a3, a4, a5, a6)
	return r0, darwinErrnoToCosmo(Errno(errno))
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

func darwinPosixSpawnWithAttr(pid *int32, path *byte, actions, attr unsafe.Pointer, argv, envp **byte) Errno {
	return darwinHostErrno(cosmoDarwinCall6(
		darwinPosixSpawnFn,
		uintptr(unsafe.Pointer(pid)),
		uintptr(unsafe.Pointer(path)),
		uintptr(actions),
		uintptr(attr),
		uintptr(unsafe.Pointer(argv)),
		uintptr(unsafe.Pointer(envp)),
	))
}

type darwinSpawnReq struct {
	pid     uintptr
	path    uintptr
	fds     uintptr
	nfds    uintptr
	dir     uintptr
	argv    uintptr
	envp    uintptr
	setpgid int32
	pgid    int32
}

func darwinSpawnReqCall(req *darwinSpawnReq) Errno {
	return darwinHostErrno(darwinHostCall2(darwinSpawnReqFn, uintptr(unsafe.Pointer(req)), 0))
}

func darwinHostSupportsSpawnAttrSetpgroup() bool {
	initDarwinHostOptionalSymbols()
	return darwinHostSymbolUsable(darwinPosixSpawnFn) &&
		darwinHostSymbolUsable(darwinPosixSpawnAttrInitFn) &&
		darwinHostSymbolUsable(darwinPosixSpawnAttrDestroyFn) &&
		darwinHostSymbolUsable(darwinPosixSpawnAttrSetflagsFn) &&
		darwinHostSymbolUsable(darwinPosixSpawnAttrSetpgroupFn) &&
		darwinPosixSpawnAttrSize != 0
}

func darwinSpawnAttrInit(attr unsafe.Pointer) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnAttrInitFn, uintptr(attr), 0))
}

func darwinSpawnAttrDestroy(attr unsafe.Pointer) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnAttrDestroyFn, uintptr(attr), 0))
}

func darwinSpawnAttrSetflags(attr unsafe.Pointer, flags int16) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnAttrSetflagsFn, uintptr(attr), uintptr(uint16(flags))))
}

func darwinSpawnAttrSetpgroup(attr unsafe.Pointer, pgid int32) Errno {
	return darwinHostErrno(cosmoDarwinCall2(darwinPosixSpawnAttrSetpgroupFn, uintptr(attr), uintptr(uint32(pgid))))
}

func darwinHostKill(pid int, sig Signal) Errno {
	_, _, errno := cosmo.RawSyscallDarwin(darwinSYS_KILL, uintptr(pid), uintptr(sig), 0, 0, 0, 0)
	return darwinErrnoToCosmo(Errno(errno))
}

func ExecutablePathDarwinHost() (string, error) {
	return "", ENOSYS
}
