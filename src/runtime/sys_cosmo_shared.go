// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

import "unsafe"

// This file contains shared syscall logic for cosmo on amd64 and arm64.
// Architecture-specific raw syscall wrappers are in sys_cosmo_amd64.s
// and sys_cosmo_arm64.s respectively.

// Darwin syscall numbers (BSD class: 0x2000000 + nr)
// These are the same on both amd64 and arm64 because Darwin uses a
// unified syscall table across architectures.
const (
	SYS_DARWIN_READ         = 0x2000003
	SYS_DARWIN_WRITE        = 0x2000004
	SYS_DARWIN_OPEN         = 0x2000005
	SYS_DARWIN_CLOSE        = 0x2000006
	SYS_DARWIN_FSTAT        = 0x2000153
	SYS_DARWIN_MMAP         = 0x20000C5
	SYS_DARWIN_MPROTECT     = 0x200004A
	SYS_DARWIN_MUNMAP       = 0x2000049
	SYS_DARWIN_IOCTL        = 0x2000036
	SYS_DARWIN_FCNTL        = 0x200005C
	SYS_DARWIN_SIGACTION    = 0x200002E
	SYS_DARWIN_SIGPROCMASK  = 0x2000030
	SYS_DARWIN_GETPID       = 0x2000014
	SYS_DARWIN_KILL         = 0x2000025
	SYS_DARWIN_EXIT         = 0x2000001
	SYS_DARWIN_ACCESS       = 0x2000021
	SYS_DARWIN_PIPE         = 0x200002A
	SYS_DARWIN_DUP          = 0x2000029
	SYS_DARWIN_CHDIR        = 0x200000C
	SYS_DARWIN_RENAME       = 0x2000080
	SYS_DARWIN_MKDIR        = 0x2000088
	SYS_DARWIN_RMDIR        = 0x2000089
	SYS_DARWIN_UNLINK       = 0x200000A
	SYS_DARWIN_CHMOD        = 0x200000F
	SYS_DARWIN_LSEEK        = 0x20000C7
	SYS_DARWIN_GETTIMEOFDAY = 0x2000074
	SYS_DARWIN_GETRLIMIT    = 0x20000C2
	SYS_DARWIN_SETRLIMIT    = 0x20000C3
	SYS_DARWIN_GETUID       = 0x2000018
	SYS_DARWIN_GETGID       = 0x200002F
	SYS_DARWIN_GETEUID      = 0x2000019
	SYS_DARWIN_GETEGID      = 0x200002B
	SYS_DARWIN_UMASK        = 0x200003C
	SYS_DARWIN_DUP2         = 0x200005A
	SYS_DARWIN_SELECT       = 0x200005D
	SYS_DARWIN_POLL         = 0x20000E6
	SYS_DARWIN_SOCKET       = 0x2000061
	SYS_DARWIN_CONNECT      = 0x2000062
	SYS_DARWIN_ACCEPT       = 0x200001E
	SYS_DARWIN_SENDTO       = 0x2000085
	SYS_DARWIN_RECVFROM     = 0x200001D
	SYS_DARWIN_SENDMSG      = 0x200001C
	SYS_DARWIN_RECVMSG      = 0x200001B
	SYS_DARWIN_BIND         = 0x2000068
	SYS_DARWIN_LISTEN       = 0x200006A
	SYS_DARWIN_GETSOCKNAME  = 0x2000020
	SYS_DARWIN_GETPEERNAME  = 0x200001F
	SYS_DARWIN_SETSOCKOPT   = 0x2000069
	SYS_DARWIN_GETSOCKOPT   = 0x2000076
	SYS_DARWIN_SHUTDOWN      = 0x2000086
	SYS_DARWIN_KQUEUE        = 0x200016A
	SYS_DARWIN_KEVENT        = 0x200016B
	SYS_DARWIN_READV         = 0x2000078
	SYS_DARWIN_WRITEV        = 0x2000079
	SYS_DARWIN_MINCORE       = 0x200004E
	SYS_DARWIN_MADVISE       = 0x200004B
	SYS_DARWIN_MSYNC         = 0x2000041
	SYS_DARWIN_MKNOD         = 0x200000E
	SYS_DARWIN_FORK          = 0x2000002
	SYS_DARWIN_VFORK         = 0x2000042
	SYS_DARWIN_EXECVE        = 0x200003B
	SYS_DARWIN_WAIT4         = 0x2000007
	SYS_DARWIN_GETPPID       = 0x2000027
	SYS_DARWIN_SETUID        = 0x2000017
	SYS_DARWIN_SETGID        = 0x20000B5
	SYS_DARWIN_SETSID        = 0x2000093
	SYS_DARWIN_SYNC          = 0x2000024
	SYS_DARWIN_FSYNC         = 0x200005F
	SYS_DARWIN_FTRUNCATE     = 0x20000C9
	SYS_DARWIN_TRUNCATE      = 0x20000C8
	SYS_DARWIN_FCHMOD        = 0x200007C
	SYS_DARWIN_FCHOWN        = 0x200007B
	SYS_DARWIN_LCHOWN        = 0x200016C
	SYS_DARWIN_GETDENTS      = 0x200004E
	SYS_DARWIN_CHFLAGS       = 0x2000022
	SYS_DARWIN_FCHFLAGS      = 0x2000023
	SYS_DARWIN_FCHDIR        = 0x200000D
	SYS_DARWIN_CHROOT        = 0x200003D
	SYS_DARWIN_PREAD         = 0x2000099
	SYS_DARWIN_PWRITE        = 0x200009A
	SYS_DARWIN_GETTIMEOFDAY2 = 0x2000074
	SYS_DARWIN_GETRUSAGE     = 0x2000075
	SYS_DARWIN_FLOCK         = 0x2000083
	SYS_DARWIN_SETITIMER     = 0x2000053
	SYS_DARWIN_GETITIMER     = 0x2000056
	SYS_DARWIN_FPATHCONF     = 0x20000C0
	SYS_DARWIN_GETDIRENTRIES = 0x20000C2
	SYS_DARWIN_OPENAT        = 0x20001CF
	SYS_DARWIN_UNLINKAT      = 0x20001D8
	SYS_DARWIN_RENAMEAT      = 0x20001D1
	SYS_DARWIN_MKDIRAT       = 0x20001DB
	SYS_DARWIN_FCHOWNAT      = 0x20001D4
	SYS_DARWIN_FCHMODAT      = 0x20001D3
	SYS_DARWIN_FACCESSAT     = 0x20001D2
	SYS_DARWIN_FSTATAT       = 0x20001D5
	SYS_DARWIN_READLINKAT    = 0x20001D9
	SYS_DARWIN_LSTAT         = 0x2000154
	SYS_DARWIN_STAT          = 0x2000152
	SYS_DARWIN_NANOSLEEP     = 0x2000154
)

// Linux syscall numbers (amd64)
const (
	SYS_LINUX_READ          = 0
	SYS_LINUX_WRITE         = 1
	SYS_LINUX_OPEN          = 2
	SYS_LINUX_CLOSE         = 3
	SYS_LINUX_STAT          = 4
	SYS_LINUX_FSTAT         = 5
	SYS_LINUX_LSTAT         = 6
	SYS_LINUX_POLL          = 7
	SYS_LINUX_LSEEK         = 8
	SYS_LINUX_MMAP          = 9
	SYS_LINUX_MPROTECT      = 10
	SYS_LINUX_MUNMAP        = 11
	SYS_LINUX_BRK           = 12
	SYS_LINUX_RT_SIGACTION  = 13
	SYS_LINUX_RT_SIGPROCMASK = 14
	SYS_LINUX_IOCTL         = 16
	SYS_LINUX_PREAD64       = 17
	SYS_LINUX_PWRITE64      = 18
	SYS_LINUX_READV         = 19
	SYS_LINUX_WRITEV        = 20
	SYS_LINUX_PIPE          = 22
	SYS_LINUX_SCHED_YIELD   = 24
	SYS_LINUX_MSYNC         = 26
	SYS_LINUX_MINCORE       = 27
	SYS_LINUX_MADVISE       = 28
	SYS_LINUX_DUP           = 32
	SYS_LINUX_DUP2          = 33
	SYS_LINUX_GETITIMER     = 36
	SYS_LINUX_SETITIMER     = 38
	SYS_LINUX_GETPID        = 39
	SYS_LINUX_SOCKET        = 41
	SYS_LINUX_CONNECT       = 42
	SYS_LINUX_ACCEPT        = 43
	SYS_LINUX_SENDTO        = 44
	SYS_LINUX_RECVFROM      = 45
	SYS_LINUX_SENDMSG       = 46
	SYS_LINUX_RECVMSG       = 47
	SYS_LINUX_SHUTDOWN      = 48
	SYS_LINUX_BIND          = 49
	SYS_LINUX_LISTEN        = 50
	SYS_LINUX_GETSOCKNAME   = 51
	SYS_LINUX_GETPEERNAME   = 52
	SYS_LINUX_SOCKETPAIR    = 53
	SYS_LINUX_SETSOCKOPT    = 54
	SYS_LINUX_GETSOCKOPT    = 55
	SYS_LINUX_FORK          = 57
	SYS_LINUX_EXECVE        = 59
	SYS_LINUX_EXIT          = 60
	SYS_LINUX_WAIT4         = 61
	SYS_LINUX_KILL          = 62
	SYS_LINUX_FCNTL         = 72
	SYS_LINUX_FSYNC         = 74
	SYS_LINUX_TRUNCATE      = 76
	SYS_LINUX_FTRUNCATE     = 77
	SYS_LINUX_GETDENTS      = 78
	SYS_LINUX_CHDIR         = 80
	SYS_LINUX_FCHDIR        = 81
	SYS_LINUX_RENAME        = 82
	SYS_LINUX_MKDIR         = 83
	SYS_LINUX_RMDIR         = 84
	SYS_LINUX_LINK          = 86
	SYS_LINUX_UNLINK        = 87
	SYS_LINUX_CHMOD         = 90
	SYS_LINUX_CHOWN         = 92
	SYS_LINUX_GETTIMEOFDAY  = 96
	SYS_LINUX_GETRLIMIT     = 97
	SYS_LINUX_GETRUSAGE     = 98
	SYS_LINUX_GETUID        = 102
	SYS_LINUX_GETGID        = 104
	SYS_LINUX_GETEUID       = 107
	SYS_LINUX_GETEGID       = 108
	SYS_LINUX_GETPPID       = 110
	SYS_LINUX_UMASK         = 95
	SYS_LINUX_SETUID        = 105
	SYS_LINUX_SETGID        = 106
	SYS_LINUX_SETSID        = 112
	SYS_LINUX_READLINK      = 89
	SYS_LINUX_SYMLINK       = 88
	SYS_LINUX_FCHMOD        = 91
	SYS_LINUX_FCHOWN        = 93
	SYS_LINUX_PREAD         = 17
	SYS_LINUX_PWRITE        = 18
	SYS_LINUX_ACCESS        = 21
	SYS_LINUX_PIPE2         = 293
	SYS_LINUX_OPENAT        = 257
	SYS_LINUX_UNLINKAT      = 263
	SYS_LINUX_RENAMEAT      = 264
	SYS_LINUX_MKDIRAT       = 265
	SYS_LINUX_FCHOWNAT      = 266
	SYS_LINUX_FCHMODAT      = 267
	SYS_LINUX_FACCESSAT     = 269
	SYS_LINUX_FSTATAT       = 262
	SYS_LINUX_READLINKAT    = 263
	SYS_LINUX_NANOSLEEP     = 35
	SYS_LINUX_GETRANDOM     = 318
)

// isDarwin returns true if the host OS is Darwin/XNU.
//
//go:nosplit
func isDarwinHost() bool {
	return cosmoIsDarwin()
}

// sysExit calls exit_group (Linux) or exit (Darwin).
//
//go:nosplit
func sysExit(code int32) {
	if isDarwinHost() {
		rawSyscallDarwin(SYS_DARWIN_EXIT, uintptr(code), 0, 0)
	} else {
		rawSyscall(SYS_LINUX_EXIT, uintptr(code), 0, 0)
	}
}

// sysGetpid returns the process ID.
//
//go:nosplit
func sysGetpid() int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_GETPID, 0, 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_GETPID, 0, 0, 0)
	}
	return int32(r)
}

// sysGettid returns the thread ID.
//
//go:nosplit
func sysGettid() int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_GETPID, 0, 0, 0) // Darwin thread_selfid
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_GETPID, 0, 0, 0)
	}
	return int32(r)
}

// sysSetitimer sets an interval timer.
//
//go:nosplit
func sysSetitimer(which int32, new, old unsafe.Pointer) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_SETITIMER, uintptr(which), uintptr(new), uintptr(old))
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_SETITIMER, uintptr(which), uintptr(new), uintptr(old))
	}
	return int32(r)
}

// sysMadvise advises the kernel about memory usage.
//
//go:nosplit
func sysMadvise(addr uintptr, length uintptr, advice int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_MADVISE, addr, length, uintptr(advice))
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_MADVISE, addr, length, uintptr(advice))
	}
	return int32(r)
}

// sysMsync synchronizes a memory-mapped file.
//
//go:nosplit
func sysMsync(addr uintptr, length uintptr, flags int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_MSYNC, addr, length, uintptr(flags))
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_MSYNC, addr, length, uintptr(flags))
	}
	return int32(r)
}

// sysAccess checks file accessibility.
//
//go:nosplit
func sysAccess(path uintptr, mode int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_ACCESS, path, uintptr(mode), 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_ACCESS, path, uintptr(mode), 0)
	}
	return int32(r)
}

// sysChdir changes the current working directory.
//
//go:nosplit
func sysChdir(path uintptr) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_CHDIR, path, 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_CHDIR, path, 0, 0)
	}
	return int32(r)
}

// sysFchdir changes the current working directory by fd.
//
//go:nosplit
func sysFchdir(fd int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_FCHDIR, uintptr(fd), 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_FCHDIR, uintptr(fd), 0, 0)
	}
	return int32(r)
}

// sysRename renames a file.
//
//go:nosplit
func sysRename(oldpath, newpath uintptr) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_RENAME, oldpath, newpath, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_RENAME, oldpath, newpath, 0)
	}
	return int32(r)
}

// sysMkdir creates a directory.
//
//go:nosplit
func sysMkdir(path uintptr, mode int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_MKDIR, path, uintptr(mode), 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_MKDIR, path, uintptr(mode), 0)
	}
	return int32(r)
}

// sysRmdir removes a directory.
//
//go:nosplit
func sysRmdir(path uintptr) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_RMDIR, path, 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_RMDIR, path, 0, 0)
	}
	return int32(r)
}

// sysUnlink removes a file.
//
//go:nosplit
func sysUnlink(path uintptr) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_UNLINK, path, 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_UNLINK, path, 0, 0)
	}
	return int32(r)
}

// sysChmod changes file permissions.
//
//go:nosplit
func sysChmod(path uintptr, mode uint32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_CHMOD, path, uintptr(mode), 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_CHMOD, path, uintptr(mode), 0)
	}
	return int32(r)
}

// sysDup duplicates a file descriptor.
//
//go:nosplit
func sysDup(fd int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_DUP, uintptr(fd), 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_DUP, uintptr(fd), 0, 0)
	}
	return int32(r)
}

// sysDup2 duplicates a file descriptor to a specific number.
//
//go:nosplit
func sysDup2(oldfd, newfd int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_DUP2, uintptr(oldfd), uintptr(newfd), 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_DUP2, uintptr(oldfd), uintptr(newfd), 0)
	}
	return int32(r)
}

// sysPipe creates a pipe.
//
//go:nosplit
func sysPipe(fds *[2]int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_PIPE, uintptr(unsafe.Pointer(fds)), 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_PIPE, uintptr(unsafe.Pointer(fds)), 0, 0)
	}
	return int32(r)
}

// sysKill sends a signal to a process.
//
//go:nosplit
func sysKill(pid int32, sig int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_KILL, uintptr(pid), uintptr(sig), 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_KILL, uintptr(pid), uintptr(sig), 0)
	}
	return int32(r)
}

// sysFsync synchronizes file in-core state with storage.
//
//go:nosplit
func sysFsync(fd int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_FSYNC, uintptr(fd), 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_FSYNC, uintptr(fd), 0, 0)
	}
	return int32(r)
}

// sysFtruncate truncates a file to a specified length.
//
//go:nosplit
func sysFtruncate(fd int32, length int64) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_FTRUNCATE, uintptr(fd), uintptr(length), 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_FTRUNCATE, uintptr(fd), uintptr(length), 0)
	}
	return int32(r)
}

// sysGetuid returns the real user ID.
//
//go:nosplit
func sysGetuid() int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_GETUID, 0, 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_GETUID, 0, 0, 0)
	}
	return int32(r)
}

// sysGetgid returns the real group ID.
//
//go:nosplit
func sysGetgid() int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_GETGID, 0, 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_GETGID, 0, 0, 0)
	}
	return int32(r)
}

// sysGeteuid returns the effective user ID.
//
//go:nosplit
func sysGeteuid() int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_GETEUID, 0, 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_GETEUID, 0, 0, 0)
	}
	return int32(r)
}

// sysGetegid returns the effective group ID.
//
//go:nosplit
func sysGetegid() int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_GETEGID, 0, 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_GETEGID, 0, 0, 0)
	}
	return int32(r)
}

// sysGetppid returns the parent process ID.
//
//go:nosplit
func sysGetppid() int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_GETPPID, 0, 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_GETPPID, 0, 0, 0)
	}
	return int32(r)
}

// sysUmask sets the file mode creation mask.
//
//go:nosplit
func sysUmask(mask int32) int32 {
	var r uintptr
	if isDarwinHost() {
		r, _, _ = rawSyscallRet(SYS_DARWIN_UMASK, uintptr(mask), 0, 0)
	} else {
		r, _, _ = rawSyscallRet(SYS_LINUX_UMASK, uintptr(mask), 0, 0)
	}
	return int32(r)
}

// rawSyscall executes a raw syscall with 3 arguments.
// Returns (r1, r2, errno). Architecture-specific implementation in .s files.
//
//go:noescape
func rawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err uintptr)

// rawSyscallRet executes a raw syscall and returns only r1.
//
//go:nosplit
func rawSyscallRet(trap, a1, a2, a3 uintptr) (uintptr, uintptr, uintptr) {
	return rawSyscall(trap, a1, a2, a3)
}

// rawSyscallDarwin executes a raw Darwin syscall with 3 arguments.
// On Darwin, the trap number includes the 0x2000000 BSD class prefix.
//
//go:noescape
func rawSyscallDarwin(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err uintptr)
