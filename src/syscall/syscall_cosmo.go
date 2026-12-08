// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Cosmopolitan system calls.
// This file is compiled as ordinary Go code,
// but it is also input to mksyscall,
// which parses the //sys lines and generates system call stubs.

//go:build cosmo

package syscall

import (
	"internal/byteorder"
	"internal/runtime/syscall/cosmo"
	"sync"
	"unsafe"
)

// Pull in entersyscall/exitsyscall for Syscall/Syscall6.

//go:linkname runtime_entersyscall runtime.entersyscall
func runtime_entersyscall()

//go:linkname runtime_entersyscallblock runtime.entersyscallblock
func runtime_entersyscallblock()

//go:linkname runtime_exitsyscall runtime.exitsyscall
func runtime_exitsyscall()

func runtimeCosmoSignalSend(sig uint32) bool

// _cosmo_hostOS is the host OS bitmask, mirrored from cosmo.HostOS().
// Accessed by rawSyscallNoError in assembly.
var _cosmo_hostOS uint32

// _darwinTableAddr holds the address of the Darwin syscall translation table.
// Accessed by rawSyscallNoError in assembly.
var _darwinTableAddr uintptr

func init() {
	_cosmo_hostOS = cosmo.HostOS()
	if _cosmo_hostOS&cosmo.HOSTXNU != 0 {
		_darwinTableAddr = cosmo.DarwinSyscallTableAddr()
	}
}

func cosmoRefreshHostState() uint32 {
	if _cosmo_hostOS == 0 {
		_cosmo_hostOS = cosmo.HostOS()
	}
	if _cosmo_hostOS&cosmo.HOSTXNU != 0 && _darwinTableAddr == 0 {
		_darwinTableAddr = cosmo.DarwinSyscallTableAddr()
	}
	return _cosmo_hostOS
}

type darwinHostMapping struct {
	length uintptr
	prot   int
	flags  int
	fd     int
	offset int64
}

var darwinHostMappings = struct {
	sync.Mutex
	byAddr map[uintptr]darwinHostMapping
}{
	byAddr: make(map[uintptr]darwinHostMapping),
}

func darwinRegisterHostMapping(addr uintptr, meta darwinHostMapping) {
	darwinHostMappings.Lock()
	darwinHostMappings.byAddr[addr] = meta
	darwinHostMappings.Unlock()
}

func darwinUnregisterHostMapping(addr uintptr) {
	darwinHostMappings.Lock()
	delete(darwinHostMappings.byAddr, addr)
	darwinHostMappings.Unlock()
}

func darwinLookupHostMapping(addr uintptr) (darwinHostMapping, bool) {
	darwinHostMappings.Lock()
	meta, ok := darwinHostMappings.byAddr[addr]
	darwinHostMappings.Unlock()
	return meta, ok
}

const (
	darwinAF_UNIX              = 0x1
	darwinAF_INET              = 0x2
	darwinAF_INET6             = 0x1e
	darwinSYS_OPEN             = 5
	darwinSYS_OPENAT           = 463
	darwinSYS_ACCESS           = 33
	darwinSYS_SOCKET           = 97
	darwinSYS_ACCEPT           = 30
	darwinSYS_SOCKETPAIR       = 135
	darwinSYS_BIND             = 104
	darwinSYS_CONNECT          = 98
	darwinSYS_LISTEN           = 106
	darwinSYS_FUTIMES          = 139
	darwinSYS_GETSOCKNAME      = 32
	darwinSYS_GETPEERNAME      = 31
	darwinSYS_SHUTDOWN         = 134
	darwinSYS_RECVFROM         = 29
	darwinSYS_SENDTO           = 133
	darwinSYS_SENDMSG          = 28
	darwinSYS_RECVMSG          = 27
	darwinSYS_SETSOCKOPT       = 105
	darwinSYS_GETSOCKOPT       = 118
	darwinSYS_WAIT4            = 7
	darwinSYS_PIPE             = 42
	darwinSYS_MKFIFO           = 132
	darwinSYS_RENAMEAT         = 465
	darwinSYS_LINKAT           = 471
	darwinSYS_UNLINKAT         = 472
	darwinSYS_READLINKAT       = 473
	darwinSYS_SYMLINKAT        = 474
	darwinSYS_MKDIRAT          = 475
	darwinSYS_FCHMODAT         = 467
	darwinSYS_FCHOWNAT         = 468
	darwinSYS_FCNTL            = 92
	darwinSYS_IOCTL            = 54
	darwinSYS_MKNOD            = 14
	darwinSYS_SENDFILE         = 337
	darwinSYS_GETDIRENTRIES64  = 344
	darwinSYS_MMAP             = 197
	darwinSYS_MSYNC            = 65
	darwinSYS_MUNMAP           = 73
	darwinSYS_KILL             = 37
	darwinSYS_SELECT           = 93
	darwinF_GETPATH            = 0x32
	darwinTIOCGETA             = 0x40487413
	darwinTIOCSETA             = 0x80487414
	darwinTIOCSETAW            = 0x80487415
	darwinTIOCSETAF            = 0x80487416
	darwinTIOCGWINSZ           = 0x40087468
	darwinSOL_SOCKET           = 0xffff
	darwinIP_MULTICAST_IF      = 0x9
	darwinIP_MULTICAST_IFINDEX = 0x42
	darwinIPV6_V6ONLY          = 0x1b
	darwinSO_ACCEPTCONN        = 0x2
	darwinSO_BROADCAST         = 0x20
	darwinSO_DEBUG             = 0x1
	darwinSO_DONTROUTE         = 0x10
	darwinSO_ERROR             = 0x1007
	darwinSO_KEEPALIVE         = 0x8
	darwinSO_LINGER            = 0x80
	darwinSO_OOBINLINE         = 0x100
	darwinSO_RCVBUF            = 0x1002
	darwinSO_RCVLOWAT          = 0x1004
	darwinSO_RCVTIMEO          = 0x1006
	darwinSO_REUSEADDR         = 0x4
	darwinSO_REUSEPORT         = 0x200
	darwinSO_SNDBUF            = 0x1001
	darwinSO_SNDLOWAT          = 0x1003
	darwinSO_SNDTIMEO          = 0x1005
	darwinSO_TYPE              = 0x1008
	darwinO_ACCMODE            = 0x3
	darwinO_APPEND             = 0x8
	darwinO_ASYNC              = 0x40
	darwinO_SYNC               = 0x80
	darwinO_NOFOLLOW           = 0x100
	darwinO_CREAT              = 0x200
	darwinO_TRUNC              = 0x400
	darwinO_EXCL               = 0x800
	darwinO_NONBLOCK           = 0x4
	darwinO_DIRECTORY          = 0x100000
	darwinO_DSYNC              = 0x400000
	darwinO_CLOEXEC            = 0x1000000
	darwinO_NOCTTY             = 0x20000
	darwinAT_FDCWD             = -0x2
	darwinAT_REMOVEDIR         = 0x80
	darwinAT_EACCESS           = 0x10
	darwinAT_SYMLINK_NOFOLLOW  = 0x20
	darwinAT_SYMLINK_FOLLOW    = 0x40
	darwinMAP_ANON             = 0x1000
	darwinMAP_PRIVATE          = 0x2
	darwinMAP_SHARED           = 0x1
	darwinTCP_KEEPALIVE        = 0x10
	darwinTCP_KEEPINTVL        = 0x101
	darwinTCP_KEEPCNT          = 0x102
)

type linuxStatT struct {
	Dev     uint64 // offset 0
	Ino     uint64 // offset 8
	Mode    uint32 // offset 16
	Nlink   uint32 // offset 20
	Uid     uint32 // offset 24
	Gid     uint32 // offset 28
	Rdev    uint64 // offset 32
	Pad1    uint64 // offset 40
	Size    int64  // offset 48
	Blksize int32  // offset 56
	Pad2    int32  // offset 60
	Blocks  int64  // offset 64
	Atim    Timespec
	Mtim    Timespec
	Ctim    Timespec
	_       [2]int32 // glibc_reserved
}

func CosmoDarwinHost() bool {
	return cosmoRefreshHostState()&cosmo.HOSTXNU != 0
}

// CosmoWindowsHost reports whether the program is running on a Windows host.
func CosmoWindowsHost() bool {
	return cosmoRefreshHostState()&cosmo.HOSTWINDOWS != 0
}

func darwinSignalFromCosmo(sig Signal) Signal {
	switch sig {
	case SIGBUS:
		return 10
	case SIGCHLD:
		return 20
	case SIGCONT:
		return 19
	case SIGIO:
		return 23
	case SIGSTOP:
		return 17
	case SIGSYS:
		return 12
	case SIGTSTP:
		return 18
	case SIGURG:
		return 16
	case SIGUSR1:
		return 30
	case SIGUSR2:
		return 31
	default:
		return sig
	}
}

func darwinKillSignal(pid int, sig Signal) (Errno, bool) {
	if pid < 0 {
		return 0, false
	}
	return 0, false
}

func isEpollWaitTrap(trap uintptr) bool {
	return trap == SYS_EPOLL_WAIT || trap == SYS_EPOLL_PWAIT
}

func windowsUnsupportedRawSyscall(trap uintptr) (uintptr, uintptr, Errno, bool) {
	if _cosmo_hostOS&cosmo.HOSTWINDOWS == 0 {
		return 0, 0, 0, false
	}
	switch trap {
	case SYS_SOCKETPAIR, SYS_RECVMSG, SYS_SENDMSG, SYS_GETDENTS64:
		return ^uintptr(0), 0, ENOSYS, true
	}
	return 0, 0, 0, false
}

func darwinOpenFlags(flags int) (int, Errno) {
	out := flags & O_ACCMODE
	rest := flags &^ O_ACCMODE

	mapBit := func(src, dst int) {
		if rest&src != 0 {
			out |= dst
			rest &^= src
		}
	}

	mapBit(O_APPEND, darwinO_APPEND)
	mapBit(O_CREAT, darwinO_CREAT)
	mapBit(O_TRUNC, darwinO_TRUNC)
	mapBit(O_EXCL, darwinO_EXCL)
	mapBit(O_NONBLOCK, darwinO_NONBLOCK)
	mapBit(O_NOFOLLOW, darwinO_NOFOLLOW)
	mapBit(O_DIRECTORY, darwinO_DIRECTORY)
	mapBit(O_DSYNC, darwinO_DSYNC)
	mapBit(O_SYNC, darwinO_SYNC)
	mapBit(O_CLOEXEC, darwinO_CLOEXEC)
	mapBit(O_NOCTTY, darwinO_NOCTTY)

	// Linux-only hint with no Darwin equivalent on 64-bit hosts.
	rest &^= O_LARGEFILE

	if rest != 0 {
		return 0, EINVAL
	}
	return out, 0
}

func darwinAtDirfd(dirfd int) int {
	if dirfd == _AT_FDCWD {
		return darwinAT_FDCWD
	}
	return dirfd
}

func darwinSockoptLevel(level int) (int, Errno) {
	switch level {
	case SOL_SOCKET:
		return darwinSOL_SOCKET, 0
	case SOL_IP, SOL_TCP:
		return level, 0
	case SOL_IPV6:
		return IPPROTO_IPV6, 0
	default:
		return level, 0
	}
}

func darwinSockoptName(level, name int) (int, Errno) {
	switch level {
	case SOL_SOCKET:
		switch name {
		case SO_ACCEPTCONN:
			return darwinSO_ACCEPTCONN, 0
		case SO_BROADCAST:
			return darwinSO_BROADCAST, 0
		case SO_DEBUG:
			return darwinSO_DEBUG, 0
		case SO_DONTROUTE:
			return darwinSO_DONTROUTE, 0
		case SO_ERROR:
			return darwinSO_ERROR, 0
		case SO_KEEPALIVE:
			return darwinSO_KEEPALIVE, 0
		case SO_LINGER:
			return darwinSO_LINGER, 0
		case SO_OOBINLINE:
			return darwinSO_OOBINLINE, 0
		case SO_RCVBUF:
			return darwinSO_RCVBUF, 0
		case SO_RCVLOWAT:
			return darwinSO_RCVLOWAT, 0
		case SO_RCVTIMEO:
			return darwinSO_RCVTIMEO, 0
		case SO_REUSEADDR:
			return darwinSO_REUSEADDR, 0
		case SO_REUSEPORT:
			return darwinSO_REUSEPORT, 0
		case SO_SNDBUF:
			return darwinSO_SNDBUF, 0
		case SO_SNDLOWAT:
			return darwinSO_SNDLOWAT, 0
		case SO_SNDTIMEO:
			return darwinSO_SNDTIMEO, 0
		case SO_TYPE:
			return darwinSO_TYPE, 0
		}
	case SOL_TCP:
		switch name {
		case TCP_KEEPIDLE:
			return darwinTCP_KEEPALIVE, 0
		case TCP_KEEPINTVL:
			return darwinTCP_KEEPINTVL, 0
		case TCP_KEEPCNT:
			return darwinTCP_KEEPCNT, 0
		}
	case SOL_IP:
		if name == IP_MULTICAST_IF {
			return darwinIP_MULTICAST_IFINDEX, 0
		}
	case SOL_IPV6: // also IPPROTO_IPV6 on Linux/Cosmo
		if name == IPV6_V6ONLY {
			return darwinIPV6_V6ONLY, 0
		}
	}
	return name, 0
}

func darwinFcntlStatusFlagsToHost(flags int) (int, Errno) {
	out := flags & O_ACCMODE
	rest := flags &^ O_ACCMODE

	mapBit := func(src, dst int) {
		if rest&src != 0 {
			out |= dst
			rest &^= src
		}
	}

	mapBit(O_APPEND, darwinO_APPEND)
	mapBit(O_ASYNC, darwinO_ASYNC)
	mapBit(O_NONBLOCK, darwinO_NONBLOCK)
	mapBit(O_SYNC, darwinO_SYNC)

	if rest != 0 {
		return 0, EINVAL
	}
	return out, 0
}

func darwinFcntlStatusFlagsFromHost(flags int) int {
	out := flags & darwinO_ACCMODE
	rest := flags &^ darwinO_ACCMODE

	mapBit := func(src, dst int) {
		if rest&src != 0 {
			out |= dst
			rest &^= src
		}
	}

	mapBit(darwinO_APPEND, O_APPEND)
	mapBit(darwinO_ASYNC, O_ASYNC)
	mapBit(darwinO_NONBLOCK, O_NONBLOCK)
	mapBit(darwinO_SYNC, O_SYNC)

	return out | rest
}

func darwinFcntlCmd(cmd int) int {
	switch cmd {
	case F_DUPFD:
		return 0x0
	case F_DUPFD_CLOEXEC:
		return 0x43
	case F_GETFD:
		return 0x1
	case F_SETFD:
		return 0x2
	case F_GETFL:
		return 0x3
	case F_SETFL:
		return 0x4
	case F_GETLK:
		return 0x7
	case F_SETLK:
		return 0x8
	case F_SETLKW:
		return 0x9
	default:
		return cmd
	}
}

func darwinUnlinkatFlags(flags int) (int, Errno) {
	out := 0
	if flags&_AT_REMOVEDIR != 0 {
		out |= darwinAT_REMOVEDIR
		flags &^= _AT_REMOVEDIR
	}
	if flags != 0 {
		return 0, EINVAL
	}
	return out, 0
}

//go:nosplit
func darwinMmapFlags(flags int) (int, Errno) {
	out := 0
	rest := flags

	mapBit := func(src, dst int) {
		if rest&src != 0 {
			out |= dst
			rest &^= src
		}
	}

	mapBit(MAP_SHARED, darwinMAP_SHARED)
	mapBit(MAP_PRIVATE, darwinMAP_PRIVATE)
	mapBit(MAP_ANON, darwinMAP_ANON)

	if rest != 0 {
		return 0, EINVAL
	}
	return out, 0
}

func darwinLinkatFlags(flags int) (int, Errno) {
	out := 0
	if flags&0x400 != 0 {
		out |= darwinAT_SYMLINK_FOLLOW
		flags &^= 0x400
	}
	if flags != 0 {
		return 0, EINVAL
	}
	return out, 0
}

func darwinMmapHostCall(addr, length uintptr, prot int, flags int, fd int, offset int64) (uintptr, Errno) {
	darwinFlags, ferr := darwinMmapFlags(flags)
	if ferr != 0 {
		return 0, ferr
	}
	r0, _, errno := cosmo.RawSyscallDarwin(
		darwinSYS_MMAP,
		addr,
		length,
		uintptr(prot),
		uintptr(darwinFlags),
		uintptr(fd),
		uintptr(offset),
	)
	if errno != 0 {
		return 0, Errno(darwinErrnoToCosmo(Errno(errno)))
	}
	return r0, 0
}

func darwinMmapHostRegister(addr, length uintptr, prot int, flags int, fd int, offset int64) (uintptr, Errno) {
	r0, err := darwinMmapHostCall(addr, length, prot, flags, fd, offset)
	if err != 0 {
		return 0, err
	}
	darwinRegisterHostMapping(r0, darwinHostMapping{
		length: length,
		prot:   prot,
		flags:  flags,
		fd:     fd,
		offset: offset,
	})
	return r0, 0
}

func darwinMunmapHost(addr, length uintptr) Errno {
	_, _, errno := cosmo.RawSyscallDarwin(darwinSYS_MUNMAP, addr, length, 0, 0, 0, 0)
	if errno != 0 {
		return Errno(darwinErrnoToCosmo(Errno(errno)))
	}
	darwinUnregisterHostMapping(addr)
	return 0
}

func darwinMremapHost(oldAddr, oldLength, newLength uintptr, flags int, newAddr uintptr) (uintptr, Errno) {
	if flags&0x2 != 0 {
		return 0, EINVAL
	}
	meta, ok := darwinLookupHostMapping(oldAddr)
	if !ok || oldLength == 0 || meta.length != oldLength {
		return 0, EINVAL
	}
	if newAddr != 0 {
		return 0, ENOSYS
	}
	newMap, err := darwinMmapHostRegister(0, newLength, meta.prot, meta.flags, meta.fd, meta.offset)
	if err != 0 {
		return 0, err
	}
	shouldCopy := meta.fd < 0 || meta.flags&MAP_ANON != 0 || meta.flags&MAP_PRIVATE != 0
	if shouldCopy {
		oldData := unsafe.Slice((*byte)(unsafe.Pointer(oldAddr)), oldLength)
		newData := unsafe.Slice((*byte)(unsafe.Pointer(newMap)), newLength)
		copyLen := len(oldData)
		if len(newData) < copyLen {
			copyLen = len(newData)
		}
		copy(newData[:copyLen], oldData[:copyLen])
	}
	if err := darwinMunmapHost(oldAddr, oldLength); err != 0 {
		darwinMunmapHost(newMap, newLength)
		return 0, err
	}
	return newMap, 0
}

//go:uintptrkeepalive
//go:nosplit
//go:norace
//go:linkname RawSyscall
func RawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return RawSyscall6(trap, a1, a2, a3, 0, 0, 0)
}

//go:uintptrkeepalive
//go:nosplit
//go:norace
//go:linkname RawSyscall6
func RawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	if r1, r2, err, ok := cosmoRawFileLifecycle(trap, a1, a2, a3); ok {
		return r1, r2, err
	}
	if r1, r2, err, ok := windowsUnsupportedRawSyscall(trap); ok {
		return r1, r2, err
	}
	if _cosmo_hostOS&(cosmo.HOSTWINDOWS|cosmo.HOSTXNU) != 0 &&
		(trap == SYS_OPENAT || cosmoHasDistinctOpen && trap == SYS_OPEN) {
		if r1, r2, err, ok := cosmoRawOpen(trap, a1, a2, a3, a4); ok {
			return r1, r2, err
		}
	}
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
		if isEpollWaitTrap(trap) {
			return handleEpollSyscall(trap, a1, a2, a3, a4, a5, a6)
		}
		switch trap {
		case SYS_INOTIFY_INIT1, SYS_INOTIFY_ADD_WATCH, SYS_INOTIFY_RM_WATCH:
			return handleInotifySyscall(trap, a1, a2, a3)
		case SYS_EPOLL_CREATE1, SYS_EPOLL_CTL:
			return handleEpollSyscall(trap, a1, a2, a3, a4, a5, a6)
		case SYS_UNAME:
			// x/sys/unix and a few deps (gosnowflake, uuid libs) call uname(2)
			// directly instead of going through os. Provide the Windows utsname
			// instead of falling through to the fatal raw SYSCALL path.
			if buf := (*Utsname)(unsafe.Pointer(a1)); buf != nil {
				windowsFillUname(buf)
			}
			return 0, 0, 0
		case SYS_FLOCK:
			// x/sys/unix calls flock(2) directly (bbolt opens its data file
			// with LOCK_EX|LOCK_NB), bypassing the syscall.Flock wrapper.
			if errno, ok := cosmoHostFlock(int(a1), int(a2)); ok {
				if errno != 0 {
					return ^uintptr(0), 0, errno
				}
				return 0, 0, 0
			}
			return ^uintptr(0), 0, ENOSYS
		case SYS_MADVISE:
			// No Windows equivalent and purely advisory; the mmap emulation
			// keeps the mapping valid without it.
			return 0, 0, 0
		}
	}
	if _cosmo_hostOS&cosmo.HOSTXNU != 0 {
		if isEpollWaitTrap(trap) {
			return handleEpollSyscall(trap, a1, a2, a3, a4, a5, a6)
		}
		switch trap {
		case SYS_INOTIFY_INIT1, SYS_INOTIFY_ADD_WATCH, SYS_INOTIFY_RM_WATCH:
			// inotify emulation requires heap allocation and goroutines,
			// so redirect to non-nosplit handler.
			return handleInotifySyscall(trap, a1, a2, a3)
		case SYS_EPOLL_CREATE1, SYS_EPOLL_CTL:
			// epoll emulation over kqueue requires heap allocation and
			// cannot run in a nosplit context. Redirect to non-nosplit
			// handler that delegates to per-call emulated functions.
			return handleEpollSyscall(trap, a1, a2, a3, a4, a5, a6)
		case SYS_KILL:
			// Darwin host: prefer libc kill(2) so signal delivery follows
			// the host's libc/runtime expectations for group and cont signals.
			sig := darwinSignalFromCosmo(Signal(a2))
			if int(a1) == Getpid() && sig == SIGCONT {
				sig = 19
			}
			if errno := darwinHostKill(int(a1), sig); errno != 0 {
				err = errno
				r1, r2 = ^uintptr(0), 0
				return
			}
			r1, r2, err = 0, 0, 0
			return
		case SYS_READ, SYS_WRITE:
			r1, r2, err = rawSyscall6Darwin(trap, a1, a2, a3, a4, a5, a6)
			return
		case SYS_CLOSE:
			if inotifyCloseCheck(int(a1)) {
				return inotifyCloseFD(int(a1))
			}
			if epollCloseCheck(int(a1)) {
				return epollCloseFD(int(a1))
			}
			r1, r2, err = rawSyscall6Darwin(trap, a1, a2, a3, a4, a5, a6)
			return
		case SYS_MMAP:
			darwinFlags, ferr := darwinMmapFlags(int(a4))
			if ferr != 0 {
				err = ferr
				return
			}
			var errno uintptr
			r1, r2, errno = cosmo.RawSyscallDarwin(
				darwinSYS_MMAP,
				a1,
				a2,
				a3,
				uintptr(darwinFlags),
				a5,
				a6,
			)
			err = Errno(darwinErrnoToCosmo(Errno(errno)))
			return
		case SYS_MUNMAP:
			var errno uintptr
			r1, r2, errno = cosmo.RawSyscallDarwin(darwinSYS_MUNMAP, a1, a2, 0, 0, 0, 0)
			err = Errno(darwinErrnoToCosmo(Errno(errno)))
			return
		case SYS_MSYNC:
			var errno uintptr
			r1, r2, errno = cosmo.RawSyscallDarwin(
				darwinSYS_MSYNC,
				a1,
				a2,
				a3,
				0,
				0,
				0,
			)
			err = Errno(darwinErrnoToCosmo(Errno(errno)))
			return
		case SYS_FCNTL:
			darwinCmd := darwinFcntlCmd(int(a2))
			darwinArg := a3
			var host darwinHostFlock
			switch int(a2) {
			case F_GETFL, F_SETFL:
				flags, ferr := darwinFcntlStatusFlagsToHost(int(a3))
				if ferr != 0 {
					err = ferr
					return
				}
				darwinArg = uintptr(flags)
			case F_GETLK, F_SETLK, F_SETLKW:
				lk := (*Flock_t)(unsafe.Pointer(a3))
				host = darwinHostFlock{
					Start:  lk.Start,
					Len:    lk.Len,
					Pid:    lk.Pid,
					Type:   darwinFlockTypeToHost(lk.Type),
					Whence: lk.Whence,
				}
				darwinArg = uintptr(unsafe.Pointer(&host))
			}
			var errno uintptr
			r1, r2, errno = cosmo.RawSyscallDarwin(darwinSYS_FCNTL, a1, uintptr(darwinCmd), darwinArg, 0, 0, 0)
			err = Errno(darwinErrnoToCosmo(Errno(errno)))
			if err != 0 {
				return
			}
			switch int(a2) {
			case F_GETFL:
				r1 = uintptr(darwinFcntlStatusFlagsFromHost(int(r1)))
			case F_GETLK:
				lk := (*Flock_t)(unsafe.Pointer(a3))
				lk.Start = host.Start
				lk.Len = host.Len
				lk.Pid = host.Pid
				lk.Type = darwinFlockTypeFromHost(host.Type)
				lk.Whence = host.Whence
			}
			return
		case SYS_FACCESSAT:
			if int(a1) != _AT_FDCWD {
				err = EBADF
				return
			}
			if a4 != 0 && int(a4) != _AT_EACCESS {
				err = EINVAL
				return
			}
			var errno uintptr
			r1, r2, errno = cosmo.RawSyscallDarwin(darwinSYS_ACCESS, a2, a3, 0, 0, 0, 0)
			err = Errno(darwinErrnoToCosmo(Errno(errno)))
			return
		case SYS_NEWFSTATAT:
			if err = darwinRawFstatatToLinux(int(a1), (*byte)(unsafe.Pointer(a2)), (*linuxStatT)(unsafe.Pointer(a3)), int(a4)); err != 0 {
				return
			}
			r1 = 0
			r2 = 0
			err = 0
			return
		case SYS_FSTAT:
			if err = darwinRawFstatToLinux(int(a1), (*linuxStatT)(unsafe.Pointer(a2))); err != 0 {
				return
			}
			r1 = 0
			r2 = 0
			err = 0
			return
		case SYS_UNAME:
			if uerr := darwinFillUname((*Utsname)(unsafe.Pointer(a1))); uerr != nil {
				err = uerr.(Errno)
				return
			}
			r1 = 0
			r2 = 0
			err = 0
			return
		case SYS_FSTATFS:
			st := (*Statfs_t)(unsafe.Pointer(a2))
			*st = Statfs_t{
				Bsize:   4096,
				Frsize:  4096,
				Namelen: 255,
			}
			r1 = 0
			r2 = 0
			err = 0
			return
		case SYS_STATFS:
			_, _, errno := cosmo.RawSyscallDarwin(darwinSYS_ACCESS, a1, 0, 0, 0, 0, 0)
			if errno != 0 {
				err = Errno(darwinErrnoToCosmo(Errno(errno)))
				r1 = ^uintptr(0)
				r2 = 0
				return
			}
			st := (*Statfs_t)(unsafe.Pointer(a2))
			*st = Statfs_t{
				Bsize:   4096,
				Frsize:  4096,
				Namelen: 255,
			}
			r1 = 0
			r2 = 0
			err = 0
			return
		case SYS_IOCTL:
			cmd := int(a2)
			switch cmd {
			case 0x5401: // TCGETS → TIOCGETA (with struct conversion)
				var dt [darwinTermiosSize]byte
				var errno uintptr
				r1, r2, errno = cosmo.RawSyscallDarwin(darwinSYS_IOCTL, a1, uintptr(darwinTIOCGETA), uintptr(unsafe.Pointer(&dt[0])), 0, 0, 0)
				if errno != 0 {
					err = Errno(darwinErrnoToCosmo(Errno(errno)))
					return
				}
				darwinToLinuxTermios(uintptr(unsafe.Pointer(&dt[0])), (*Termios)(unsafe.Pointer(a3)))
				err = 0
				return
			case 0x5402, 0x5403, 0x5404: // TCSETS/TCSETSW/TCSETSF (with struct conversion)
				var dt [darwinTermiosSize]byte
				linuxToDarwinTermios((*Termios)(unsafe.Pointer(a3)), uintptr(unsafe.Pointer(&dt[0])))
				var darwinCmd uintptr
				switch cmd {
				case 0x5402:
					darwinCmd = darwinTIOCSETA
				case 0x5403:
					darwinCmd = darwinTIOCSETAW
				case 0x5404:
					darwinCmd = darwinTIOCSETAF
				}
				var errno uintptr
				r1, r2, errno = cosmo.RawSyscallDarwin(darwinSYS_IOCTL, a1, darwinCmd, uintptr(unsafe.Pointer(&dt[0])), 0, 0, 0)
				err = Errno(darwinErrnoToCosmo(Errno(errno)))
				return
			case 0x5413: // TIOCGWINSZ (Linux) → TIOCGWINSZ (Darwin)
				var errno uintptr
				r1, r2, errno = cosmo.RawSyscallDarwin(darwinSYS_IOCTL, a1, uintptr(darwinTIOCGWINSZ), a3, 0, 0, 0)
				err = Errno(darwinErrnoToCosmo(Errno(errno)))
				return
			}
		}
	}
	var errno uintptr
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
		// Nothing below handles this trap on the Windows host. The remaining
		// implementation is cosmo.Syscall6, which issues a raw Linux SYSCALL —
		// fatal under the Windows-on-ARM x64 emulator (xtajit64 fail-fasts with
		// c0000409). Native Windows reports unsupported POSIX syscalls as
		// errors, so return ENOSYS and let callers fall back or degrade.
		return ^uintptr(0), 0, ENOSYS
	}
	r1, r2, errno = cosmo.Syscall6(trap, a1, a2, a3, a4, a5, a6)
	err = Errno(errno)
	return
}

func cosmoStringFromPointer(ptr uintptr) (string, Errno) {
	if ptr == 0 {
		return "", EFAULT
	}
	const maxPath = 4096
	for n := 0; n < maxPath; n++ {
		if *(*byte)(unsafe.Pointer(ptr + uintptr(n))) == 0 {
			return string(unsafe.Slice((*byte)(unsafe.Pointer(ptr)), n)), 0
		}
	}
	return "", ENAMETOOLONG
}

// darwinGetcwd implements getcwd for Darwin host using fcntl(F_GETPATH).
// Called from Syscall6 when trap == SYS_GETCWD on Darwin.
func darwinGetcwd(buf, size uintptr) (r1, r2 uintptr, err Errno) {
	// Open current directory
	var dot = [2]byte{'.', 0}
	fd, _, errno := cosmo.RawSyscallDarwin(darwinSYS_OPENAT,
		^uintptr(1), // AT_FDCWD on Darwin (-2 as unsigned)
		uintptr(unsafe.Pointer(&dot[0])),
		uintptr(0), // no O_CLOEXEC — not needed for F_GETPATH
		0, 0, 0)
	if errno != 0 {
		return 0, 0, Errno(darwinErrnoToCosmo(Errno(errno)))
	}
	defer cosmo.RawSyscallDarwin(6 /* close */, fd, 0, 0, 0, 0, 0)

	// Get full path via fcntl(F_GETPATH)
	var pathBuf [1024]byte
	_, _, errno = cosmo.RawSyscallDarwin(darwinSYS_FCNTL,
		fd, uintptr(darwinF_GETPATH),
		uintptr(unsafe.Pointer(&pathBuf[0])),
		0, 0, 0)
	if errno != 0 {
		return 0, 0, Errno(darwinErrnoToCosmo(Errno(errno)))
	}

	// Find the length of the path
	n := 0
	for n < len(pathBuf) && pathBuf[n] != 0 {
		n++
	}

	// Copy to output buffer
	if uintptr(n) >= size {
		return 0, 0, ERANGE
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(buf)), n), pathBuf[:n])
	*(*byte)(unsafe.Pointer(buf + uintptr(n))) = 0
	r1 = uintptr(n)
	return r1, 0, 0
}

//go:nosplit
//go:linkname Syscall
func Syscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	if r1, r2, err, ok := cosmoRawFileLifecycle(trap, a1, a2, a3); ok {
		return r1, r2, err
	}
	if r1, r2, err, ok := cosmoRawFileIO(trap, a1, a2, a3, 0); ok {
		return r1, r2, err
	}
	if r1, r2, err, ok := cosmoRawStat(trap, a1, a2, a3, 0); ok {
		return r1, r2, err
	}
	if trap == SYS_MUNMAP {
		if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
			err = cosmoErrorErrno(cosmoHostMunmap(a1, a2))
			return
		}
	}
	if trap == SYS_MPROTECT && _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
		err = cosmoErrorErrno(cosmoHostMprotect(a1, a2, int(a3)))
		return
	}
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 && trap == SYS_GETCWD {
		if r1, r2, err, ok := cosmoHostGetcwd(unsafe.Pointer(a1), a2); ok {
			return r1, r2, err
		}
	}
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 && trap == SYS_GETRANDOM {
		if r1, r2, err, ok := cosmoHostGetrandom(unsafe.Pointer(a1), a2, a3); ok {
			return r1, r2, err
		}
	}
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
		if isEpollWaitTrap(trap) {
			return handleEpollSyscall(trap, a1, a2, a3, 0, 0, 0)
		}
		switch trap {
		case SYS_INOTIFY_INIT1, SYS_INOTIFY_ADD_WATCH, SYS_INOTIFY_RM_WATCH:
			return handleInotifySyscall(trap, a1, a2, a3)
		case SYS_EPOLL_CREATE1:
			return handleEpollSyscall(trap, a1, 0, 0, 0, 0, 0)
		case SYS_EPOLL_CTL:
			return handleEpollSyscall(trap, a1, a2, a3, 0, 0, 0)
		case SYS_FLOCK:
			// Handle before runtime_entersyscall: cosmoHostFlock can grow the
			// stack, which is not allowed between entersyscall and exitsyscall.
			if errno, ok := cosmoHostFlock(int(a1), int(a2)); ok {
				if errno != 0 {
					return ^uintptr(0), 0, errno
				}
				return 0, 0, 0
			}
			return ^uintptr(0), 0, ENOSYS
		case SYS_MADVISE:
			return 0, 0, 0
		}
		if r1, r2, err, ok := cosmoHostIoctlDispatch(trap, a1, a2, a3); ok {
			return r1, r2, err
		}
	}
	if _cosmo_hostOS&cosmo.HOSTXNU != 0 {
		if isEpollWaitTrap(trap) {
			return handleEpollSyscall(trap, a1, a2, a3, 0, 0, 0)
		}
		switch trap {
		case SYS_GETCWD:
			return darwinGetcwd(a1, a2)
		case SYS_INOTIFY_INIT1, SYS_INOTIFY_ADD_WATCH, SYS_INOTIFY_RM_WATCH:
			return handleInotifySyscall(trap, a1, a2, a3)
		case SYS_EPOLL_CREATE1:
			return handleEpollSyscall(trap, a1, 0, 0, 0, 0, 0)
		case SYS_EPOLL_CTL:
			return handleEpollSyscall(trap, a1, a2, a3, 0, 0, 0)
		case SYS_MUNMAP:
			err = darwinMunmapHost(a1, a2)
			return
		}
	}
	runtime_entersyscall()
	r1, r2, err = RawSyscall6(trap, a1, a2, a3, 0, 0, 0)
	runtime_exitsyscall()
	return
}

//go:uintptrkeepalive
//go:nosplit
//go:linkname Syscall6
func Syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	if r1, r2, err, ok := cosmoRawFileLifecycle(trap, a1, a2, a3); ok {
		return r1, r2, err
	}
	if r1, r2, err, ok := cosmoRawFileIO(trap, a1, a2, a3, a4); ok {
		return r1, r2, err
	}
	if r1, r2, err, ok := cosmoRawStat(trap, a1, a2, a3, a4); ok {
		return r1, r2, err
	}
	if trap == SYS_OPENAT || cosmoHasDistinctOpen && trap == SYS_OPEN {
		if r1, r2, err, ok := cosmoRawOpen(trap, a1, a2, a3, a4); ok {
			return r1, r2, err
		}
	}
	if trap == SYS_MMAP {
		if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
			r1, e := cosmoHostMmap(a1, a2, int(a3), int(a4), int(a5), int64(a6))
			return r1, 0, cosmoErrorErrno(e)
		}
	}
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 && trap == SYS_GETCWD {
		if r1, r2, err, ok := cosmoHostGetcwd(unsafe.Pointer(a1), a2); ok {
			return r1, r2, err
		}
	}
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 && trap == SYS_GETRANDOM {
		if r1, r2, err, ok := cosmoHostGetrandom(unsafe.Pointer(a1), a2, a3); ok {
			return r1, r2, err
		}
	}
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
		if isEpollWaitTrap(trap) {
			return handleEpollSyscall(trap, a1, a2, a3, a4, a5, a6)
		}
		switch trap {
		case SYS_INOTIFY_INIT1, SYS_INOTIFY_ADD_WATCH, SYS_INOTIFY_RM_WATCH:
			return handleInotifySyscall(trap, a1, a2, a3)
		case SYS_EPOLL_CREATE1, SYS_EPOLL_CTL:
			return handleEpollSyscall(trap, a1, a2, a3, a4, a5, a6)
		case SYS_UNAME:
			// See the matching case in RawSyscall6: x/sys/unix calls uname(2)
			// directly, so serve the Windows utsname instead of a raw SYSCALL.
			if buf := (*Utsname)(unsafe.Pointer(a1)); buf != nil {
				windowsFillUname(buf)
			}
			return 0, 0, 0
		case SYS_COPY_FILE_RANGE, SYS_SENDFILE:
			// Not available on the Windows host; let callers fall back to
			// the generic read/write copy paths.
			return 0, 0, ENOSYS
		case SYS_FLOCK:
			if errno, ok := cosmoHostFlock(int(a1), int(a2)); ok {
				if errno != 0 {
					return ^uintptr(0), 0, errno
				}
				return 0, 0, 0
			}
			return ^uintptr(0), 0, ENOSYS
		case SYS_MADVISE:
			return 0, 0, 0
		case SYS_SPLICE:
			return 0, 0, EINVAL
		}
		if r1, r2, err, ok := cosmoHostIoctlDispatch(trap, a1, a2, a3); ok {
			return r1, r2, err
		}
	}
	if _cosmo_hostOS&cosmo.HOSTXNU != 0 {
		if isEpollWaitTrap(trap) {
			return handleEpollSyscall(trap, a1, a2, a3, a4, a5, a6)
		}
		switch trap {
		case SYS_GETCWD:
			return darwinGetcwd(a1, a2)
		case SYS_INOTIFY_INIT1, SYS_INOTIFY_ADD_WATCH, SYS_INOTIFY_RM_WATCH:
			return handleInotifySyscall(trap, a1, a2, a3)
		case SYS_EPOLL_CREATE1, SYS_EPOLL_CTL:
			return handleEpollSyscall(trap, a1, a2, a3, a4, a5, a6)
		case SYS_MMAP:
			r1, err = darwinMmapHostRegister(a1, a2, int(a3), int(a4), int(a5), int64(a6))
			return
		case SYS_MREMAP:
			r1, err = darwinMremapHost(a1, a2, a3, int(a4), a5)
			return
		case SYS_MUNMAP:
			err = darwinMunmapHost(a1, a2)
			return
		}
	}
	runtime_entersyscall()
	if _cosmo_hostOS&cosmo.HOSTWINDOWS != 0 {
		// Unhandled trap on the Windows host; see the matching guard in
		// RawSyscall6. Never fall through to the raw SYSCALL path.
		runtime_exitsyscall()
		return ^uintptr(0), 0, ENOSYS
	}
	r1, r2, err = RawSyscall6(trap, a1, a2, a3, a4, a5, a6)
	runtime_exitsyscall()
	return
}

func cosmoErrorErrno(err error) Errno {
	if err == nil {
		return 0
	}
	if errno, ok := err.(Errno); ok {
		return errno
	}
	return EIO
}

func Sysinfo(info *Sysinfo_t) (err error) {
	_, _, e1 := RawSyscall(SYS_SYSINFO, uintptr(unsafe.Pointer(info)), 0, 0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func rawSyscallNoError(trap, a1, a2, a3 uintptr) (r1, r2 uintptr)
func rawVforkSyscall(trap, a1, a2, a3 uintptr) (r1 uintptr, err Errno)

func rawSyscall6Darwin(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)

/*
 * Wrapped
 */

func Access(path string, mode uint32) (err error) {
	return Faccessat(_AT_FDCWD, path, mode, 0)
}

func Chmod(path string, mode uint32) (err error) {
	if errno, ok := cosmoHostChmod(path, mode); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	return Fchmodat(_AT_FDCWD, path, mode, 0)
}

func Chown(path string, uid int, gid int) (err error) {
	return Fchownat(_AT_FDCWD, path, uid, gid, 0)
}

func Creat(path string, mode uint32) (fd int, err error) {
	return Open(path, O_CREAT|O_WRONLY|O_TRUNC, mode)
}

//sys	faccessat(dirfd int, path string, mode uint32, flags int) (err error) = SYS_FACCESSAT

func Faccessat(dirfd int, path string, mode uint32, flags int) (err error) {
	if errno, ok := cosmoHostFaccessat(dirfd, path, mode, flags); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	return faccessat(dirfd, path, mode, flags)
}

//sys	fchmodat(dirfd int, path string, mode uint32, flags int) (err error) = SYS_FCHMODAT

func Fchmodat(dirfd int, path string, mode uint32, flags int) error {
	// Windows has no POSIX mode bits. cosmoHostChmod already accepts a no-op
	// override on the Windows host, so keep the observable behaviour (nil on
	// success) while avoiding a raw fchmodat(2) that would hit the emulator's
	// unsupported SYSCALL.
	if CosmoHostWindows() {
		errno, ok := cosmoHostChmod(path, mode)
		if !ok {
			return ENOSYS
		}
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	if CosmoDarwinHost() {
		_p0, err := BytePtrFromString(path)
		if err != nil {
			return err
		}
		darwinFlags := 0
		switch flags {
		case 0:
		case _AT_SYMLINK_NOFOLLOW:
			darwinFlags = darwinAT_SYMLINK_NOFOLLOW
		default:
			return EINVAL
		}
		_, _, e1 := cosmo.RawSyscallDarwin(
			darwinSYS_FCHMODAT,
			uintptr(darwinAtDirfd(dirfd)),
			uintptr(unsafe.Pointer(_p0)),
			uintptr(mode),
			uintptr(darwinFlags),
			0,
			0,
		)
		if e1 != 0 {
			return errnoErr(Errno(e1))
		}
		return nil
	}
	return fchmodat(dirfd, path, mode, flags)
}

//sys	linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) (err error)

func Linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
	return linkat(olddirfd, oldpath, newdirfd, newpath, flags)
}

func Link(oldpath string, newpath string) (err error) {
	return linkat(_AT_FDCWD, oldpath, _AT_FDCWD, newpath, 0)
}

func Mkdir(path string, mode uint32) (err error) {
	if errno, ok := cosmoHostMkdir(path, mode); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	return Mkdirat(_AT_FDCWD, path, mode)
}

func Mkfifo(path string, mode uint32) (err error) {
	if CosmoDarwinHost() {
		_p0, err := BytePtrFromString(path)
		if err != nil {
			return err
		}
		_, _, e1 := cosmo.RawSyscallDarwin(darwinSYS_MKFIFO, uintptr(unsafe.Pointer(_p0)), uintptr(mode), 0, 0, 0, 0)
		if e1 != 0 {
			return errnoErr(Errno(e1))
		}
		return nil
	}
	return Mknod(path, mode|S_IFIFO, 0)
}

func Mknod(path string, mode uint32, dev int) (err error) {
	return Mknodat(_AT_FDCWD, path, mode, dev)
}

func Open(path string, mode int, perm uint32) (fd int, err error) {
	return openat(_AT_FDCWD, path, mode|O_LARGEFILE, perm)
}

//sys	openat(dirfd int, path string, flags int, mode uint32) (fd int, err error)

func Openat(dirfd int, path string, flags int, mode uint32) (fd int, err error) {
	return openat(dirfd, path, flags|O_LARGEFILE, mode)
}

func Readlinkat(dirfd int, path string, buf []byte) (int, error) {
	if n, errno, ok := cosmoHostReadlinkat(dirfd, path, buf); ok {
		if errno != 0 {
			return n, errnoErr(errno)
		}
		return n, nil
	}
	return readlinkat(dirfd, path, buf)
}

func Pipe(p []int) error {
	return Pipe2(p, 0)
}

//sysnb pipe2(p *[2]_C_int, flags int) (err error)

func Pipe2(p []int, flags int) error {
	if len(p) != 2 {
		return EINVAL
	}
	if errno, ok := cosmoHostPipe2(p, flags); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	if cosmoRefreshHostState()&cosmo.HOSTXNU != 0 {
		if flags&^(O_CLOEXEC|O_NONBLOCK) != 0 {
			return EINVAL
		}
		r0, r1, e1 := cosmo.RawSyscallDarwin(darwinSYS_PIPE, 0, 0, 0, 0, 0, 0)
		if e1 != 0 {
			return errnoErr(Errno(e1))
		}
		p[0], p[1] = int(r0), int(r1)
		if flags&O_CLOEXEC != 0 {
			CloseOnExec(p[0])
			CloseOnExec(p[1])
		}
		if flags&O_NONBLOCK != 0 {
			if err := SetNonblock(p[0], true); err != nil {
				Close(p[0])
				Close(p[1])
				return err
			}
			if err := SetNonblock(p[1], true); err != nil {
				Close(p[0])
				Close(p[1])
				return err
			}
		}
		return nil
	}
	var pp [2]_C_int
	err := pipe2(&pp, flags)
	if err == nil {
		p[0] = int(pp[0])
		p[1] = int(pp[1])
	}
	return err
}

//sys	readlinkat(dirfd int, path string, buf []byte) (n int, err error)

func Readlink(path string, buf []byte) (n int, err error) {
	if n, errno, ok := cosmoHostReadlinkat(_AT_FDCWD, path, buf); ok {
		if errno != 0 {
			return n, errnoErr(errno)
		}
		return n, nil
	}
	return readlinkat(_AT_FDCWD, path, buf)
}

func Rename(oldpath string, newpath string) (err error) {
	return Renameat(_AT_FDCWD, oldpath, _AT_FDCWD, newpath)
}

func Rmdir(path string) error {
	if errno, ok := cosmoHostUnlinkat(_AT_FDCWD, path, _AT_REMOVEDIR); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	if cosmoRefreshHostState()&cosmo.HOSTXNU != 0 {
		return cosmoDarwinUnlinkat(_AT_FDCWD, path, _AT_REMOVEDIR)
	}
	return unlinkat(_AT_FDCWD, path, _AT_REMOVEDIR)
}

//sys	symlinkat(oldpath string, newdirfd int, newpath string) (err error)

func Symlink(oldpath string, newpath string) (err error) {
	return symlinkat(oldpath, _AT_FDCWD, newpath)
}

func Unlink(path string) error {
	if errno, ok := cosmoHostUnlinkat(_AT_FDCWD, path, 0); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	if cosmoRefreshHostState()&cosmo.HOSTXNU != 0 {
		return cosmoDarwinUnlinkat(_AT_FDCWD, path, 0)
	}
	return unlinkat(_AT_FDCWD, path, 0)
}

//sys	unlinkat(dirfd int, path string, flags int) (err error)

func Unlinkat(dirfd int, path string) error {
	if errno, ok := cosmoHostUnlinkat(dirfd, path, 0); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	if cosmoRefreshHostState()&cosmo.HOSTXNU != 0 {
		return cosmoDarwinUnlinkat(dirfd, path, 0)
	}
	return unlinkat(dirfd, path, 0)
}

func UnlinkatFlags(dirfd int, path string, flags int) error {
	if errno, ok := cosmoHostUnlinkat(dirfd, path, flags); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	if cosmoRefreshHostState()&cosmo.HOSTXNU != 0 {
		return cosmoDarwinUnlinkat(dirfd, path, flags)
	}
	return unlinkat(dirfd, path, flags)
}

func cosmoDarwinUnlinkat(dirfd int, path string, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	darwinFlags, errno := darwinUnlinkatFlags(flags)
	if errno != 0 {
		return errno
	}
	_, _, hostErr := cosmo.RawSyscallDarwin(
		darwinSYS_UNLINKAT,
		uintptr(darwinAtDirfd(dirfd)),
		uintptr(unsafe.Pointer(p)),
		uintptr(darwinFlags),
		0, 0, 0,
	)
	if hostErr != 0 {
		return errnoErr(darwinErrnoToCosmo(Errno(hostErr)))
	}
	return nil
}

func Utimes(path string, tv []Timeval) (err error) {
	if len(tv) != 2 {
		return EINVAL
	}
	return utimes(path, (*[2]Timeval)(unsafe.Pointer(&tv[0])))
}

//sys	utimensat(dirfd int, path string, times *[2]Timespec, flag int) (err error)

func UtimesNano(path string, ts []Timespec) (err error) {
	if len(ts) != 2 {
		return EINVAL
	}
	times := (*[2]Timespec)(unsafe.Pointer(&ts[0]))
	if errno, ok := cosmoHostUtimesNano(path, times); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	if cosmoRefreshHostState()&cosmo.HOSTXNU != 0 {
		fd, err := Open(path, O_RDONLY|O_CLOEXEC, 0)
		if err != nil {
			return err
		}
		defer Close(fd)
		tv := [2]Timeval{
			NsecToTimeval(TimespecToNsec(ts[0])),
			NsecToTimeval(TimespecToNsec(ts[1])),
		}
		_, _, e1 := cosmo.RawSyscallDarwin(darwinSYS_FUTIMES, uintptr(fd), uintptr(unsafe.Pointer(&tv[0])), 0, 0, 0, 0)
		if e1 != 0 {
			return errnoErr(darwinErrnoToCosmo(Errno(e1)))
		}
		return nil
	}
	return utimensat(_AT_FDCWD, path, times, 0)
}

const ImplementsGetwd = true

//sys	Getcwd(buf []byte) (n int, err error)

func Getwd() (wd string, err error) {
	var buf [PathMax]byte
	n, err := Getcwd(buf[0:])
	if err != nil {
		return "", err
	}
	if n < 1 || n > len(buf) || buf[n-1] != 0 {
		return "", EINVAL
	}
	if buf[0] != '/' {
		return "", ENOENT
	}
	return string(buf[0 : n-1]), nil
}

func Getgroups() (gids []int, err error) {
	n, err := getgroups(0, nil)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}

	if n < 0 || n > 1<<20 {
		return nil, EINVAL
	}
	a := make([]_Gid_t, n)
	n, err = getgroups(n, &a[0])
	if err != nil {
		return nil, err
	}
	gids = make([]int, n)
	for i, v := range a[0:n] {
		gids[i] = int(v)
	}
	return
}

func Setgroups(gids []int) (err error) {
	if len(gids) == 0 {
		return setgroups(0, nil)
	}

	a := make([]_Gid_t, len(gids))
	for i, v := range gids {
		a[i] = _Gid_t(v)
	}
	return setgroups(len(a), &a[0])
}

type WaitStatus uint32

func (w WaitStatus) Exited() bool { return w&0x7f == 0 }

func (w WaitStatus) ExitStatus() int {
	if !w.Exited() {
		return -1
	}
	return int(w>>8) & 0xff
}

func (w WaitStatus) Signaled() bool { return w&0x7f != 0x7f && w&0x7f != 0 }

func (w WaitStatus) Signal() Signal {
	if !w.Signaled() {
		return -1
	}
	return Signal(w & 0x7f)
}

func (w WaitStatus) CoreDump() bool { return w.Signaled() && w&0x80 == 0x80 }

func (w WaitStatus) Stopped() bool { return w&0xff == 0x7f }

func (w WaitStatus) Continued() bool { return w == 0xffff }

func (w WaitStatus) StopSignal() Signal {
	if !w.Stopped() {
		return -1
	}
	return Signal(w>>8) & 0xff
}

func (w WaitStatus) TrapCause() int {
	if w.StopSignal() != SIGTRAP {
		return -1
	}
	return int(w>>8) >> 8
}

//sys	wait4(pid int, wstatus *_C_int, options int, rusage *Rusage) (wpid int, err error)

func Wait4(pid int, wstatus *WaitStatus, options int, rusage *Rusage) (wpid int, err error) {
	var status _C_int
	if wpid, status, err, ok := cosmoHostWait4(pid, options); ok {
		if wstatus != nil {
			*wstatus = status
		}
		return wpid, err
	}
	if cosmoRefreshHostState()&cosmo.HOSTXNU != 0 {
		r0, _, e1 := cosmo.RawSyscallDarwin(darwinSYS_WAIT4, uintptr(pid), uintptr(unsafe.Pointer(&status)), uintptr(options), uintptr(unsafe.Pointer(rusage)), 0, 0)
		wpid = int(r0)
		if e1 != 0 {
			err = errnoErr(Errno(e1))
		}
		if wstatus != nil {
			*wstatus = WaitStatus(status)
		}
		return
	}
	wpid, err = wait4(pid, &status, options, rusage)
	if wstatus != nil {
		*wstatus = WaitStatus(status)
	}
	return
}

// Mkdirat handles Darwin mkdir (no mkdirat) when dirfd == AT_FDCWD.
func Mkdirat(dirfd int, path string, mode uint32) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	if cosmoRefreshHostState()&cosmo.HOSTXNU != 0 {
		// Darwin exposes mkdirat with the same ABI as Linux, but with a different number.
		_, _, e1 := cosmo.RawSyscallDarwin(darwinSYS_MKDIRAT, uintptr(darwinAtDirfd(dirfd)), uintptr(unsafe.Pointer(_p0)), uintptr(mode), 0, 0, 0)
		if e1 != 0 {
			err = Errno(e1)
		}
		return
	}
	_, _, e1 := Syscall6(SYS_MKDIRAT, uintptr(dirfd), uintptr(unsafe.Pointer(_p0)), uintptr(mode), 0, 0, 0)
	if e1 != 0 {
		err = e1
	}
	return
}

func Symlinkat(oldpath string, newdirfd int, newpath string) error {
	return symlinkat(oldpath, newdirfd, newpath)
}

//sys	mknodat(dirfd int, path string, mode uint32, dev int) (err error)
//sys	fchownat(dirfd int, path string, uid int, gid int, flags int) (err error)

func Mknodat(dirfd int, path string, mode uint32, dev int) error {
	if CosmoDarwinHost() {
		_p0, err := BytePtrFromString(path)
		if err != nil {
			return err
		}
		// Darwin mknod(2) takes (path, mode, dev) — no dirfd.
		// If dirfd != AT_FDCWD, we need to resolve the path first.
		if dirfd != _AT_FDCWD {
			return EINVAL
		}
		_, _, e1 := cosmo.RawSyscallDarwin(
			darwinSYS_MKNOD,
			uintptr(unsafe.Pointer(_p0)),
			uintptr(mode),
			uintptr(dev),
			0,
			0,
			0,
		)
		if e1 != 0 {
			return errnoErr(Errno(e1))
		}
		return nil
	}
	return mknodat(dirfd, path, mode, dev)
}

func Fchownat(dirfd int, path string, uid int, gid int, flags int) error {
	// Windows has no POSIX ownership. A raw fchownat(2) here would reach the
	// Linux SYSCALL instruction, which the Windows-on-ARM x64 emulator
	// (xtajit64) rejects with a fail-fast (c0000409). Match the native Windows
	// behaviour of os.Chown: report the operation as unsupported, but do not
	// crash. Several programs (minify --preserve, archive restorers) call
	// Chown right after writing an output file.
	if CosmoHostWindows() {
		return ENOSYS
	}
	if CosmoDarwinHost() {
		_p0, err := BytePtrFromString(path)
		if err != nil {
			return err
		}
		darwinFlags := 0
		switch flags {
		case 0:
		case _AT_SYMLINK_NOFOLLOW:
			darwinFlags = darwinAT_SYMLINK_NOFOLLOW
		default:
			return EINVAL
		}
		_, _, e1 := cosmo.RawSyscallDarwin(
			darwinSYS_FCHOWNAT,
			uintptr(darwinAtDirfd(dirfd)),
			uintptr(unsafe.Pointer(_p0)),
			uintptr(uid),
			uintptr(gid),
			uintptr(darwinFlags),
			0,
		)
		if e1 != 0 {
			return errnoErr(Errno(e1))
		}
		return nil
	}
	return fchownat(dirfd, path, uid, gid, flags)
}

//sys	Renameat(olddirfd int, oldpath string, newdirfd int, newpath string) (err error)

//sys	sendfile(outfd int, infd int, offset *int64, count int) (written int, err error)
//sys	Fstatfs(fd int, buf *Statfs_t) (err error)
//sys	Statfs(path string, buf *Statfs_t) (err error)

// Constants
const (
	_AT_FDCWD            = -0x64
	_AT_REMOVEDIR        = 0x200
	_AT_SYMLINK_NOFOLLOW = 0x100
	_AT_EACCESS          = 0x20
)

// fstat, fstatat, Lstat, Stat are implemented in stat_cosmo_arm64.go
// with Darwin struct stat conversion.

func Fstat(fd int, stat *Stat_t) (err error) {
	if errno, ok := cosmoHostFstat(fd, stat); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	return fstat(fd, stat)
}

func Fstatat(dirfd int, path string, stat *Stat_t, flags int) (err error) {
	if errno, ok := cosmoHostFstatat(dirfd, path, stat, flags); ok {
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	var p *byte
	p, err = BytePtrFromString(path)
	if err != nil {
		return err
	}
	return fstatat(dirfd, p, stat, flags)
}

func Lchown(path string, uid int, gid int) (err error) {
	return Fchownat(_AT_FDCWD, path, uid, gid, _AT_SYMLINK_NOFOLLOW)
}

//sys	getgroups(n int, list *_Gid_t) (nn int, err error)
//sys	setgroups(n int, list *_Gid_t) (err error)
//sys	utimes(path string, times *[2]Timeval) (err error)
//sys	futimesat(dirfd int, path string, times *[2]Timeval) (err error)

func Gettimeofday(tv *Timeval) (err error) {
	return gettimeofday(tv, nil)
}

//sys	gettimeofday(tv *Timeval, tz *byte) (err error)

// Compatibility aliases

func EpollCreate(size int) (fd int, err error) {
	if size <= 0 {
		return -1, EINVAL
	}
	return EpollCreate1(0)
}

//sys	EpollCreate1(flag int) (fd int, err error)
//sys	EpollCtl(epfd int, op int, fd int, event *EpollEvent) (err error)
//sys	EpollWait(epfd int, events []EpollEvent, msec int) (n int, err error)

//sys	Dup(oldfd int) (fd int, err error)
//sys	Dup3(oldfd int, newfd int, flags int) (err error)

func Dup2(oldfd int, newfd int) (err error) {
	return Dup3(oldfd, newfd, 0)
}

//sysnb	Getpid() (pid int)
//sysnb	Getppid() (ppid int)
//sysnb	Gettid() (tid int)
//sysnb	Getuid() (uid int)
//sysnb	Geteuid() (euid int)
//sysnb	Getgid() (gid int)
//sysnb	Getegid() (egid int)
//sys	Chdir(path string) (err error)
//sys	Chroot(path string) (err error)
//sys	Close(fd int) (err error)
//sys	Fchdir(fd int) (err error)
//sys	Fchmod(fd int, mode uint32) (err error)
//sys	Fchown(fd int, uid int, gid int) (err error)
//sys	Fdatasync(fd int) (err error)
//sys	Fsync(fd int) (err error)
//sys	Ftruncate(fd int, length int64) (err error)
//sys	Getpgid(pid int) (pgid int, err error)
//sys	Getpgrp() (pid int)
//sys	Kill(pid int, sig Signal) (err error)
//sys	Nanosleep(time *Timespec, leftover *Timespec) (err error)
//sys	Read(fd int, p []byte) (n int, err error)
//sys	Pread(fd int, p []byte, offset int64) (n int, err error)
//sys	Pwrite(fd int, p []byte, offset int64) (n int, err error)
//sys	Seek(fd int, offset int64, whence int) (off int64, err error) = SYS_LSEEK
//sys	Setfsgid(gid int) (err error)
//sys	Setfsuid(uid int) (err error)
//sys	Setpgid(pid int, pgid int) (err error)
//sys	Setsid() (pid int, err error)
//sys	Setuid(uid int) (err error)
//sys	Setgid(gid int) (err error)
//sys	Setreuid(ruid int, euid int) (err error)
//sys	Setregid(rgid int, egid int) (err error)
//sys	Setresuid(ruid int, euid int, suid int) (err error)
//sys	Setresgid(rgid int, egid int, sgid int) (err error)
//sys	Sync()
//sys	Truncate(path string, length int64) (err error)
//sys	Umask(mask int) (oldmask int)
//sys	uname(buf *Utsname) (err error)

func Uname(buf *Utsname) error {
	if CosmoDarwinHost() {
		return darwinFillUname(buf)
	}
	if cosmoHostWindows() {
		return windowsFillUname(buf)
	}
	return uname(buf)
}

func darwinFillUname(buf *Utsname) error {
	// Darwin host fallback for GOOS=cosmo.
	//
	// The low-level host-side resolution/call paths for uname(3) and sysctl-based
	// queries remain unreliable in APE binaries on Darwin today. Until that lower
	// layer is hardened, provide a conservative, host-agnostic utsname instead of
	// returning ENOSYS to Linux-oriented consumers such as x/sys/unix and
	// transitive deps like gosnowflake.
	//
	// Important: do not encode host architecture assumptions here. Future Darwin
	// hosts may be arm64 or amd64; keep the fallback explicitly generic.
	utsnameSet(&buf.Sysname[0], "Darwin")
	utsnameSet(&buf.Nodename[0], "localhost")
	utsnameSet(&buf.Release[0], "unknown")
	utsnameSet(&buf.Version[0], "unknown")
	utsnameSet(&buf.Machine[0], "unknown")
	return nil
}

func windowsFillUname(buf *Utsname) error {
	utsnameSet(&buf.Sysname[0], "Windows")
	utsnameSet(&buf.Nodename[0], "localhost")
	utsnameSet(&buf.Release[0], "unknown")
	utsnameSet(&buf.Version[0], "Windows NT")
	utsnameSet(&buf.Machine[0], "x86_64")
	return nil
}

func utsnameSet(dst *byte, s string) {
	const fieldLen = 65
	for i := 0; i < fieldLen; i++ {
		*(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(dst)) + uintptr(i))) = 0
	}
	for i := 0; i < len(s) && i < fieldLen-1; i++ {
		*(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(dst)) + uintptr(i))) = s[i]
	}
}

//sys	Write(fd int, p []byte) (n int, err error)
//sys	munmap(addr uintptr, length uintptr) (err error)
//sys	mmap(addr uintptr, length uintptr, prot int, flags int, fd int, offset int64) (xaddr uintptr, err error)

func Mmap(fd int, offset int64, length int, prot int, flags int) (data []byte, err error) {
	return mapper.Mmap(fd, offset, length, prot, flags)
}

func Munmap(b []byte) (err error) {
	return mapper.Munmap(b)
}

var mapper = &mmapper{
	active: make(map[*byte][]byte),
	mmap:   mmapHostAware,
	munmap: munmapHostAware,
}

func mmapHostAware(addr uintptr, length uintptr, prot int, flags int, fd int, offset int64) (uintptr, error) {
	if cosmoHostWindows() {
		return cosmoHostMmap(addr, length, prot, flags, fd, offset)
	}
	if CosmoDarwinHost() {
		r0, err := darwinMmapHostRegister(addr, length, prot, flags, fd, offset)
		if err != 0 {
			return 0, errnoErr(err)
		}
		return uintptr(r0), nil
	}
	return mmap(addr, length, prot, flags, fd, offset)
}

func munmapHostAware(addr uintptr, length uintptr) error {
	if cosmoHostWindows() {
		return cosmoHostMunmap(addr, length)
	}
	if CosmoDarwinHost() {
		err := darwinMunmapHost(addr, length)
		if err != 0 {
			return errnoErr(err)
		}
		return nil
	}
	return munmap(addr, length)
}

//sys	Ioctl(fd int, req int, arg uintptr) (err error)
//sys	Fcntl(fd int, cmd int, arg int) (val int, err error)
//sys	Socket(domain int, typ int, proto int) (fd int, err error)
//sys	bind(s int, addr unsafe.Pointer, addrlen _Socklen) (err error)
//sys	connect(s int, addr unsafe.Pointer, addrlen _Socklen) (err error)
//sys	listen(s int, backlog int) (err error)
//sys	accept4(s int, rsa *RawSockaddrAny, addrlen *_Socklen, flags int) (fd int, err error)
//sys	getsockopt(s int, level int, name int, val unsafe.Pointer, vallen *_Socklen) (err error)
//sys	setsockopt(s int, level int, name int, val unsafe.Pointer, vallen uintptr) (err error)
//sys	recvfrom(fd int, p []byte, flags int, from *RawSockaddrAny, fromlen *_Socklen) (n int, err error)
//sys	sendto(s int, buf []byte, flags int, to unsafe.Pointer, addrlen _Socklen) (err error)
//sys	shutdown(s int, how int) (err error)
//sys	recvmsg(s int, msg *Msghdr, flags int) (n int, err error)
//sys	sendmsg(s int, msg *Msghdr, flags int) (n int, err error)
//sys	getpeername(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error)
//sys	getsockname(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error)

func SetsockoptIPMreqn(fd, level, opt int, mreq *IPMreqn) (err error) {
	if cosmoHostWindows() && level == IPPROTO_IP && opt == IP_MULTICAST_IF {
		if mreq == nil {
			return EINVAL
		}
		addr := mreq.Address
		return setsockopt(fd, level, opt, unsafe.Pointer(&addr[0]), unsafe.Sizeof(addr))
	}
	if CosmoDarwinHost() && opt == IP_MULTICAST_IF {
		if mreq == nil {
			return EINVAL
		}
		if mreq.Ifindex == 0 {
			zero := uint32(0)
			return setsockopt(fd, level, darwinIP_MULTICAST_IF, unsafe.Pointer(&zero), unsafe.Sizeof(zero))
		}
		ifindex := uint32(mreq.Ifindex)
		return setsockopt(fd, level, darwinIP_MULTICAST_IFINDEX, unsafe.Pointer(&ifindex), unsafe.Sizeof(ifindex))
	}
	return setsockopt(fd, level, opt, unsafe.Pointer(mreq), unsafe.Sizeof(*mreq))
}

func Accept(fd int) (nfd int, sa Sockaddr, err error) {
	var rsa RawSockaddrAny
	var len _Socklen = SizeofSockaddrAny
	nfd, err = accept4(fd, &rsa, &len, 0)
	if err != nil {
		return
	}
	sa, err = anyToSockaddr(&rsa)
	if err != nil {
		Close(nfd)
		nfd = 0
	}
	return
}

func Accept4(fd int, flags int) (nfd int, sa Sockaddr, err error) {
	var rsa RawSockaddrAny
	var len _Socklen = SizeofSockaddrAny
	nfd, err = accept4(fd, &rsa, &len, flags)
	if err != nil {
		return
	}
	if len > SizeofSockaddrAny {
		panic("RawSockaddrAny too small")
	}
	sa, err = anyToSockaddr(&rsa)
	if err != nil {
		Close(nfd)
		nfd = 0
	}
	return
}

func Getsockname(fd int) (sa Sockaddr, err error) {
	var rsa RawSockaddrAny
	var len _Socklen = SizeofSockaddrAny
	if err = getsockname(fd, &rsa, &len); err != nil {
		return
	}
	return anyToSockaddr(&rsa)
}

//sys	fcntl(fd int, cmd int, arg int) (val int, err error)

func direntIno(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Ino), unsafe.Sizeof(Dirent{}.Ino))
}

func direntReclen(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Reclen), unsafe.Sizeof(Dirent{}.Reclen))
}

func direntNamlen(buf []byte) (uint64, bool) {
	reclen, ok := direntReclen(buf)
	if !ok {
		return 0, false
	}
	return reclen - uint64(unsafe.Offsetof(Dirent{}.Name)), true
}

//sys	getrlimit(resource int, rlim *Rlimit) (err error) = SYS_GETRLIMIT
//sysnb	prlimit1(pid int, resource int, newlimit *Rlimit, old *Rlimit) (err error) = SYS_PRLIMIT64

// golang.org/x/sys linknames prlimit.
// Do not remove or change the type signature.
//
//go:linkname prlimit
func prlimit(pid int, resource int, newlimit *Rlimit, old *Rlimit) (err error) {
	return prlimit1(pid, resource, newlimit, old)
}

func Getrlimit(resource int, rlim *Rlimit) (err error) {
	_, _, e1 := RawSyscall6(SYS_GETRLIMIT, uintptr(resource), uintptr(unsafe.Pointer(rlim)), 0, 0, 0, 0)
	if e1 != 0 {
		err = e1
	}
	return
}

// setrlimit sets a resource limit.
func setrlimit(resource int, rlim *Rlimit) (err error) {
	_, _, e1 := RawSyscall6(SYS_SETRLIMIT, uintptr(resource), uintptr(unsafe.Pointer(rlim)), 0, 0, 0, 0)
	if e1 != 0 {
		err = e1
	}
	return
}

func ReadDirent(fd int, buf []byte) (n int, err error) {
	if n, errno, ok := cosmoHostReadDirent(fd, buf); ok {
		if errno != 0 {
			return 0, errnoErr(errno)
		}
		return n, nil
	}
	if CosmoDarwinHost() {
		return readDirentDarwinHost(fd, buf)
	}
	return Getdents(fd, buf)
}

func readDirentDarwinHost(fd int, buf []byte) (int, error) {
	var base uint64
	tmp := make([]byte, len(buf))
	p := uintptr(unsafe.Pointer(&_zero))
	if len(tmp) > 0 {
		p = uintptr(unsafe.Pointer(&tmp[0]))
	}
	r0, _, e1 := cosmo.RawSyscallDarwin(
		darwinSYS_GETDIRENTRIES64,
		uintptr(fd),
		p,
		uintptr(len(tmp)),
		uintptr(unsafe.Pointer(&base)),
		0,
		0,
	)
	if e1 != 0 {
		return 0, errnoErr(Errno(e1))
	}
	n := int(r0)
	if n == 0 {
		return 0, nil
	}
	tmp = tmp[:n]

	const (
		darwinDirentInoOff    = 0
		darwinDirentReclenOff = 16
		darwinDirentNamlenOff = 18
		darwinDirentTypeOff   = 20
		darwinDirentNameOff   = 21
	)

	nameOff := int(unsafe.Offsetof(Dirent{}.Name))
	reclenOff := int(unsafe.Offsetof(Dirent{}.Reclen))
	typeOff := int(unsafe.Offsetof(Dirent{}.Type))
	w := 0

	for len(tmp) > 0 {
		reclen := int(byteorder.LEUint16(tmp[darwinDirentReclenOff:]))
		if reclen <= 0 || reclen > len(tmp) {
			break
		}
		rec := tmp[:reclen]
		tmp = tmp[reclen:]

		namlen := int(byteorder.LEUint16(rec[darwinDirentNamlenOff:]))
		if namlen < 0 || darwinDirentNameOff+namlen > len(rec) {
			continue
		}

		outReclen := nameOff + namlen + 1
		if w+outReclen > len(buf) {
			break
		}

		out := buf[w : w+outReclen]
		for i := range out {
			out[i] = 0
		}
		byteorder.LEPutUint64(out[darwinDirentInoOff:], byteorder.LEUint64(rec[darwinDirentInoOff:]))
		byteorder.LEPutUint16(out[reclenOff:], uint16(outReclen))
		out[typeOff] = rec[darwinDirentTypeOff]
		copy(out[nameOff:], rec[darwinDirentNameOff:darwinDirentNameOff+namlen])
		w += outReclen
	}
	return w, nil
}

func Shutdown(s int, how int) (err error) {
	return shutdown(s, how)
}

func Listen(s int, backlog int) (err error) {
	return listen(s, backlog)
}

func Getrusage(who int, rusage *Rusage) (err error) {
	_, _, e1 := Syscall(SYS_GETRUSAGE, uintptr(who), uintptr(unsafe.Pointer(rusage)), 0)
	if e1 != 0 {
		err = e1
	}
	return
}

type SockaddrNetlink struct {
	Family uint16
	Pad    uint16
	Pid    uint32
	Groups uint32
	raw    RawSockaddrNetlink
}

func (sa *SockaddrNetlink) sockaddr() (unsafe.Pointer, _Socklen, error) {
	sa.raw.Family = AF_NETLINK
	sa.raw.Pad = sa.Pad
	sa.raw.Pid = sa.Pid
	sa.raw.Groups = sa.Groups
	return unsafe.Pointer(&sa.raw), SizeofSockaddrNetlink, nil
}
