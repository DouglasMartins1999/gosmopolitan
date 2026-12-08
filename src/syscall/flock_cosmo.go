// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/runtime/syscall/cosmo"
	"unsafe"
)

type darwinHostFlock struct {
	Start  int64
	Len    int64
	Pid    int32
	Type   int16
	Whence int16
}

func darwinFlockTypeToHost(typ int16) int16 {
	switch typ {
	case F_RDLCK:
		return 0x1
	case F_WRLCK:
		return 0x3
	case F_UNLCK:
		return 0x2
	default:
		return typ
	}
}

func darwinFlockTypeFromHost(typ int16) int16 {
	switch typ {
	case 0x1:
		return F_RDLCK
	case 0x3:
		return F_WRLCK
	case 0x2:
		return F_UNLCK
	default:
		return typ
	}
}

// Flock performs a flock syscall for the LOCK_SH, LOCK_EX, or LOCK_UN command.
func Flock(fd int, how int) (err error) {
	if CosmoWindowsHost() {
		// flock(2) has no Windows equivalent; emulate it with the byte-range
		// locks used by fcntl(F_SETLK).  Returning ENOSYS here breaks any
		// consumer that opens a database with LOCK_EX|LOCK_NB (bbolt).
		if errno, ok := cosmoHostFlock(fd, how); ok {
			if errno != 0 {
				return errnoErr(errno)
			}
			return nil
		}
	}
	if CosmoDarwinHost() {
		// Darwin flock is syscall 131. Use RawSyscallDarwin to bypass
		// the translation table which doesn't have this mapping.
		_, _, errno := cosmo.RawSyscallDarwin(131, uintptr(fd), uintptr(how), 0, 0, 0, 0)
		if errno != 0 {
			return Errno(darwinErrnoToCosmo(Errno(errno)))
		}
		return nil
	}
	_, _, e1 := Syscall(SYS_FLOCK, uintptr(fd), uintptr(how), 0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

// FcntlFlock performs a fcntl syscall for the [F_GETLK], [F_SETLK] or [F_SETLKW] command.
func FcntlFlock(fd uintptr, cmd int, lk *Flock_t) error {
	if CosmoDarwinHost() {
		host := darwinHostFlock{
			Start:  lk.Start,
			Len:    lk.Len,
			Pid:    lk.Pid,
			Type:   darwinFlockTypeToHost(lk.Type),
			Whence: lk.Whence,
		}
		_, _, errno := cosmo.RawSyscallDarwin(darwinSYS_FCNTL, fd, uintptr(darwinFcntlCmd(cmd)), uintptr(unsafe.Pointer(&host)), 0, 0, 0)
		if errno != 0 {
			return Errno(darwinErrnoToCosmo(Errno(errno)))
		}
		lk.Start = host.Start
		lk.Len = host.Len
		lk.Pid = host.Pid
		lk.Type = darwinFlockTypeFromHost(host.Type)
		lk.Whence = host.Whence
		return nil
	}
	_, _, errno := Syscall(SYS_FCNTL, fd, uintptr(cmd), uintptr(unsafe.Pointer(lk)))
	if errno == 0 {
		return nil
	}
	return errno
}
