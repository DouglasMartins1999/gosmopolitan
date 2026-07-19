//go:build cosmo && arm64

package syscall

import (
	"internal/runtime/syscall/cosmo"
	"unsafe"
)

const cosmoHasDistinctOpen = false

//go:nosplit
func cosmoRawFileLifecycle(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno, ok bool) {
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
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
		}
	}
	return 0, 0, 0, false
}

func cosmoRawOpen(trap, dirfd, pathPtr, flags, mode uintptr) (r1, r2 uintptr, err Errno, ok bool) {
	if trap != SYS_OPENAT {
		return 0, 0, 0, false
	}
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
		path, errno := cosmoStringFromPointer(pathPtr)
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		fd, errno, _ := cosmoHostOpenat(int(dirfd), path, int(flags), uint32(mode))
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return uintptr(fd), 0, 0, true
	}
	if _cosmo_hostOS&cosmo.HOSTXNU == 0 {
		return 0, 0, 0, false
	}
	darwinFlags, errno := darwinOpenFlags(int(flags))
	if errno != 0 {
		return ^uintptr(0), 0, errno, true
	}
	r1, r2, hostErr := cosmo.RawSyscallDarwin(darwinSYS_OPENAT, uintptr(darwinAtDirfd(int(dirfd))), pathPtr, uintptr(darwinFlags), mode, 0, 0)
	return r1, r2, Errno(darwinErrnoToCosmo(Errno(hostErr))), true
}

func cosmoRawStat(trap, a1, a2, a3, a4 uintptr) (r1, r2 uintptr, err Errno, ok bool) {
	return 0, 0, 0, false
}

func cosmoRawFileIO(trap, a1, a2, a3, a4 uintptr) (r1, r2 uintptr, err Errno, ok bool) {
	return 0, 0, 0, false
}
