//go:build cosmo && amd64

package syscall

import (
	"internal/runtime/syscall/cosmo"
	"unsafe"
)

const cosmoHasDistinctOpen = true

// Pointer arguments arrive as uintptr (that is the shape of syscall.Syscall).
// Every dispatcher in this file is //go:nosplit. That is what makes the
// uintptr -> unsafe.Pointer conversions below safe: a nosplit function cannot
// move, so a pointer derived from a raw argument is still valid when it is
// handed to the (splittable) Windows implementation, and the callee's pointer
// arguments are adjusted if the stack grows later. A non-nosplit dispatcher
// would convert *after* its own stack copy and write into the abandoned stack
// (that is exactly how TIOCGWINSZ used to answer 0x0).
//
//go:nosplit
func cosmoRawFileLifecycle(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno, ok bool) {
	if _cosmo_hostOS&cosmo.HOSTWINDOWS == 0 {
		return 0, 0, 0, false
	}
	switch trap {
	case SYS_CLOCK_GETTIME:
		errno, _ := cosmoHostClockGettime(int(a1), (*Timespec)(unsafe.Pointer(a2)))
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return 0, 0, 0, true
	case SYS_GETTIMEOFDAY:
		errno, _ := cosmoHostGettimeofday((*Timeval)(unsafe.Pointer(a1)))
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return 0, 0, 0, true
	case SYS_FACCESSAT:
		path, errno := cosmoStringFromPointer(a2)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		errno, _ = cosmoHostFaccessat(int(a1), path, uint32(a3), 0)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return 0, 0, 0, true
	case SYS_ACCESS:
		path, errno := cosmoStringFromPointer(a1)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		errno, _ = cosmoHostFaccessat(_AT_FDCWD, path, uint32(a2), 0)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return 0, 0, 0, true
	case SYS_CLOSE:
		if int(a1) < 0 {
			return 0, 0, 0, false
		}
		// Standard descriptors are owned by the APE runtime, not the Windows
		// handle registries below. Keep their close path out of this nosplit
		// dispatcher, whose registry locks may require stack growth.
		if a1 <= 2 {
			return 0, 0, 0, false
		}
		if !cosmoHostIsSocket(int(a1)) {
			if _, tracked := cosmoHostFileStateFor(int(a1)); !tracked {
				return 0, 0, 0, false
			}
		}
		errno, handled := cosmoHostClose(int(a1))
		if !handled {
			return 0, 0, 0, false
		}
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return 0, 0, 0, true
	case SYS_UNLINK:
		path, errno := cosmoStringFromPointer(a1)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		errno, _ = cosmoHostUnlinkat(_AT_FDCWD, path, 0)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return 0, 0, 0, true
	case SYS_UNLINKAT:
		path, errno := cosmoStringFromPointer(a2)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		errno, _ = cosmoHostUnlinkat(int(a1), path, int(a3))
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return 0, 0, 0, true
	default:
		return 0, 0, 0, false
	}
}

//go:nosplit
func cosmoRawOpen(trap, a1, a2, a3, a4 uintptr) (r1, r2 uintptr, err Errno, ok bool) {
	const linuxRawOLargefile = 0x8000

	var pathPtr uintptr
	var dirfd, flags int
	var mode uint32
	switch trap {
	case SYS_OPEN:
		pathPtr, dirfd, flags, mode = a1, _AT_FDCWD, int(a2), uint32(a3)
	case SYS_OPENAT:
		pathPtr, dirfd, flags, mode = a2, int(a1), int(a3), uint32(a4)
	default:
		return 0, 0, 0, false
	}
	// Some Linux libc implementations pass the historical O_LARGEFILE bit
	// even though it is a no-op in the amd64 kernel ABI.
	flags &^= linuxRawOLargefile
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
		path, errno := cosmoStringFromPointer(pathPtr)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		fd, errno, _ := cosmoHostOpenat(dirfd, path, flags, mode)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return uintptr(fd), 0, 0, true
	}
	if _cosmo_hostOS&cosmo.HOSTXNU == 0 {
		return 0, 0, 0, false
	}
	darwinFlags, errno := darwinOpenFlags(flags)
	if errno != 0 {
		return ^uintptr(0), 0, errno, true
	}
	if trap == SYS_OPEN {
		r1, r2, hostErr := cosmo.RawSyscallDarwin(darwinSYS_OPEN, pathPtr, uintptr(darwinFlags), uintptr(mode), 0, 0, 0)
		return r1, r2, Errno(darwinErrnoToCosmo(Errno(hostErr))), true
	}
	r1, r2, hostErr := cosmo.RawSyscallDarwin(darwinSYS_OPENAT, uintptr(darwinAtDirfd(dirfd)), pathPtr, uintptr(darwinFlags), uintptr(mode), 0, 0)
	return r1, r2, Errno(darwinErrnoToCosmo(Errno(hostErr))), true
}

//go:nosplit
func cosmoRawStat(trap, a1, a2, a3, a4 uintptr) (r1, r2 uintptr, err Errno, ok bool) {
	if _cosmo_hostOS&cosmo.HOSTWINDOWS == 0 {
		return 0, 0, 0, false
	}
	var errno Errno
	switch trap {
	case SYS_STAT, SYS_LSTAT:
		path, pathErr := cosmoStringFromPointer(a1)
		if pathErr != 0 {
			return ^uintptr(0), 0, pathErr, true
		}
		errno, ok = cosmoHostFstatat(_AT_FDCWD, path, (*Stat_t)(unsafe.Pointer(a2)), 0)
	case SYS_FSTAT:
		errno, ok = cosmoHostFstat(int(a1), (*Stat_t)(unsafe.Pointer(a2)))
	case SYS_NEWFSTATAT:
		path, pathErr := cosmoStringFromPointer(a2)
		if pathErr != 0 {
			return ^uintptr(0), 0, pathErr, true
		}
		errno, ok = cosmoHostFstatat(int(a1), path, (*Stat_t)(unsafe.Pointer(a3)), int(a4))
	default:
		return 0, 0, 0, false
	}
	if !ok {
		return 0, 0, 0, false
	}
	if errno != 0 {
		return ^uintptr(0), 0, errno, true
	}
	return 0, 0, 0, true
}

//go:nosplit
func cosmoRawFileIO(trap, a1, a2, a3, a4 uintptr) (r1, r2 uintptr, err Errno, ok bool) {
	if _cosmo_hostOS&cosmo.HOSTWINDOWS == 0 {
		return 0, 0, 0, false
	}
	switch trap {
	case SYS_LSEEK:
		off, errno, ok := cosmoHostSeek(int(a1), int64(a2), int(a3))
		if !ok {
			return 0, 0, 0, false
		}
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return uintptr(off), 0, 0, true
	case SYS_PREAD64, SYS_PWRITE64:
		if a3 > uintptr(^uint(0)>>1) || a2 == 0 && a3 != 0 {
			return ^uintptr(0), 0, EFAULT, true
		}
		p := unsafe.Slice((*byte)(unsafe.Pointer(a2)), int(a3))
		var n int
		var errno Errno
		if trap == SYS_PREAD64 {
			n, errno, ok = cosmoHostPreadFile(int(a1), p, int64(a4))
		} else {
			n, errno, ok = cosmoHostPwriteFile(int(a1), p, int64(a4))
		}
		if !ok {
			return 0, 0, 0, false
		}
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return uintptr(n), 0, 0, true
	case SYS_FTRUNCATE:
		errno, ok := cosmoHostFtruncate(int(a1), int64(a2))
		if !ok {
			return 0, 0, 0, false
		}
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return 0, 0, 0, true
	case SYS_FSYNC:
		errno, ok := cosmoHostFsync(int(a1))
		if !ok {
			return 0, 0, 0, false
		}
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return 0, 0, 0, true
	case SYS_FCNTL:
		cmd := int(a2)
		switch cmd {
		case 36: // Linux F_OFD_GETLK.
			cmd = F_GETLK
		case 37: // Linux F_OFD_SETLK.
			cmd = F_SETLK
		case 38: // Linux F_OFD_SETLKW.
			cmd = F_SETLKW
		}
		switch cmd {
		case F_GETLK, F_SETLK, F_SETLKW:
			if a3 == 0 {
				return ^uintptr(0), 0, EFAULT, true
			}
			lk := (*Flock_t)(unsafe.Pointer(a3))
			errno, ok := cosmoHostFcntlLock(int(a1), cmd, lk)
			if !ok {
				return 0, 0, 0, false
			}
			if errno != 0 {
				return ^uintptr(0), 0, errno, true
			}
			return 0, 0, 0, true
		default:
			return 0, 0, 0, false
		}
	default:
		return 0, 0, 0, false
	}
}
