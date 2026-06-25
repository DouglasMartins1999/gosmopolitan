// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "textflag.h"

// func Syscall6(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr)
//
// Dispatches to Darwin (SYSCALL) or Linux (SYSCALL) based on hostOS.
// On Darwin, translates Linux amd64 syscall numbers to Darwin numbers
// using a lookup table. Unmapped numbers return ENOSYS.
TEXT ·Syscall6(SB),NOSPLIT,$0-80
	MOVQ	num+0(FP), R8
	MOVL	·hostOS(SB), R10
	TESTL	$8, R10			// HOSTXNU
	JZ	linux_path

	CMPQ	R8, $318			// getrandom
	JEQ	darwin_getrandom

	CMPQ	R8, $296
	JAE	darwin_enosys

	// Darwin path: translate Linux syscall number to Darwin number.
	LEAQ	darwin_syscall_table(SB), BX
	SHLQ	$2, R8			// R8 = linux_nr * 4
	ADDQ	R8, BX			// BX = &table[linux_nr]
	MOVL	(BX), AX		// AX = darwin number (0 = ENOSYS)
	TESTL	AX, AX
	JZ	darwin_enosys
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	MOVQ	a4+32(FP), R10
	MOVQ	a5+40(FP), R8
	MOVQ	a6+48(FP), R9
	SYSCALL
	JCS	darwin_err
	MOVQ	AX, r1+56(FP)
	MOVQ	DX, r2+64(FP)
	MOVQ	$0, errno+72(FP)
	RET

darwin_err:
	MOVQ	$-1, CX
	MOVQ	CX, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	CALL	darwin_errno_to_cosmo<>(SB)
	MOVQ	AX, errno+72(FP)
	RET

darwin_getrandom:
	MOVQ	a1+8(FP), DI		// buf
	MOVQ	a2+16(FP), SI		// len
	CMPQ	SI, $256
	JA	darwin_getrandom_einval
	MOVQ	$0x20001F4, AX		// getentropy
	SYSCALL
	JCS	darwin_err
	MOVQ	a2+16(FP), AX
	MOVQ	AX, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	MOVQ	$0, errno+72(FP)
	RET

darwin_getrandom_einval:
	MOVQ	$-1, CX
	MOVQ	CX, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	MOVQ	$22, AX
	MOVQ	AX, errno+72(FP)
	RET

darwin_enosys:
	MOVQ	$-1, CX
	MOVQ	CX, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	MOVQ	$38, AX			// ENOSYS
	MOVQ	AX, errno+72(FP)
	RET

linux_path:
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	MOVQ	a4+32(FP), R10
	MOVQ	a5+40(FP), R8
	MOVQ	a6+48(FP), R9
	MOVQ	num+0(FP), AX
	SYSCALL
	CMPQ	AX, $-4095
	JAE	linux_err
	MOVQ	AX, r1+56(FP)
	MOVQ	DX, r2+64(FP)
	MOVQ	$0, errno+72(FP)
	RET

linux_err:
	MOVQ	$-1, CX
	MOVQ	CX, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	NEGQ	AX
	MOVQ	AX, errno+72(FP)
	RET

// func DarwinSyscallTableAddr() uintptr
// Returns the address of the Darwin syscall translation table.
// Used by the syscall package's rawSyscallNoError for cross-package access.
TEXT ·DarwinSyscallTableAddr(SB),NOSPLIT,$0-8
	LEAQ	darwin_syscall_table(SB), AX
	MOVQ	AX, ret+0(FP)
	RET

// func RawSyscallDarwin(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr)
// Calls a Darwin syscall directly (SYSCALL) without translation.
// Used for syscalls where argument order differs between Linux and Darwin.
TEXT ·RawSyscallDarwin(SB),NOSPLIT,$0-80
	MOVQ	num+0(FP), AX
	ORQ	$0x2000000, AX
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	MOVQ	a4+32(FP), R10
	MOVQ	a5+40(FP), R8
	MOVQ	a6+48(FP), R9
	SYSCALL
	JCS	raw_darwin_err
	MOVQ	AX, r1+56(FP)
	MOVQ	DX, r2+64(FP)
	MOVQ	$0, errno+72(FP)
	RET
raw_darwin_err:
	MOVQ	$-1, CX
	MOVQ	CX, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	CALL	darwin_errno_to_cosmo<>(SB)
	MOVQ	AX, errno+72(FP)
	RET

// Translate Darwin/XNU errno values to Cosmopolitan/Linux errno values.
// Input in AX, output in AX.
TEXT darwin_errno_to_cosmo<>(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$35, CX		// EAGAIN / EWOULDBLOCK
	CMPQ	AX, CX
	JEQ	darwin_errno_eagain
	MOVQ	$36, CX		// EINPROGRESS
	CMPQ	AX, CX
	JEQ	darwin_errno_einprogress
	MOVQ	$37, CX		// EALREADY
	CMPQ	AX, CX
	JEQ	darwin_errno_ealready
	MOVQ	$43, CX		// EPROTONOSUPPORT
	CMPQ	AX, CX
	JEQ	darwin_errno_eprotonosupport
	MOVQ	$45, CX		// EOPNOTSUPP
	CMPQ	AX, CX
	JEQ	darwin_errno_eopnotsupp
	MOVQ	$48, CX		// EADDRINUSE
	CMPQ	AX, CX
	JEQ	darwin_errno_eaddrinuse
	MOVQ	$49, CX		// EADDRNOTAVAIL
	CMPQ	AX, CX
	JEQ	darwin_errno_eaddrnotavail
	MOVQ	$53, CX		// ECONNABORTED
	CMPQ	AX, CX
	JEQ	darwin_errno_econnaborted
	MOVQ	$54, CX		// ECONNRESET
	CMPQ	AX, CX
	JEQ	darwin_errno_econnreset
	MOVQ	$56, CX		// EISCONN
	CMPQ	AX, CX
	JEQ	darwin_errno_eisconn
	MOVQ	$57, CX		// ENOTCONN
	CMPQ	AX, CX
	JEQ	darwin_errno_enotconn
	MOVQ	$60, CX		// ETIMEDOUT
	CMPQ	AX, CX
	JEQ	darwin_errno_etimedout
	MOVQ	$61, CX		// ECONNREFUSED
	CMPQ	AX, CX
	JEQ	darwin_errno_econnrefused
	RET

darwin_errno_eagain:
	MOVQ	$11, AX		// EAGAIN
	RET
darwin_errno_einprogress:
	MOVQ	$115, AX
	RET
darwin_errno_ealready:
	MOVQ	$114, AX
	RET
darwin_errno_eprotonosupport:
	MOVQ	$93, AX
	RET
darwin_errno_eopnotsupp:
	MOVQ	$95, AX
	RET
darwin_errno_eaddrinuse:
	MOVQ	$98, AX
	RET
darwin_errno_eaddrnotavail:
	MOVQ	$99, AX
	RET
darwin_errno_econnaborted:
	MOVQ	$103, AX
	RET
darwin_errno_econnreset:
	MOVQ	$104, AX
	RET
darwin_errno_eisconn:
	MOVQ	$106, AX
	RET
darwin_errno_enotconn:
	MOVQ	$107, AX
	RET
darwin_errno_etimedout:
	MOVQ	$110, AX
	RET
darwin_errno_econnrefused:
	MOVQ	$111, AX
	RET

// Darwin syscall number lookup table, indexed by Linux amd64 syscall number.
// Each entry is a 32-bit Darwin syscall number. 0 means ENOSYS.
// Layout: darwin_syscall_table[linux_nr] = darwin_nr
//
// See ape/loader_syslib.h for Syslib table offsets (preferred for I/O).
// This table covers syscalls that go through raw SYSCALL.
//
// Linux amd64 syscall numbers (different from arm64 in some places).

// Linux 0x00-0x0f
DATA darwin_syscall_table+0x000(SB)/4, $0x2000003	// 0 read
DATA darwin_syscall_table+0x004(SB)/4, $0x2000004	// 1 write
DATA darwin_syscall_table+0x008(SB)/4, $0x2000005	// 2 open
DATA darwin_syscall_table+0x00c(SB)/4, $0x2000006	// 3 close
DATA darwin_syscall_table+0x010(SB)/4, $0x2000152	// 4 stat
DATA darwin_syscall_table+0x014(SB)/4, $0x2000153	// 5 fstat
DATA darwin_syscall_table+0x018(SB)/4, $0x2000154	// 6 lstat
DATA darwin_syscall_table+0x01c(SB)/4, $0x20000E6	// 7 poll
DATA darwin_syscall_table+0x020(SB)/4, $0x20000C7	// 8 lseek
DATA darwin_syscall_table+0x024(SB)/4, $0x20000C5	// 9 mmap
DATA darwin_syscall_table+0x028(SB)/4, $0x200004A	// 10 mprotect
DATA darwin_syscall_table+0x02c(SB)/4, $0x2000049	// 11 munmap
DATA darwin_syscall_table+0x030(SB)/4, $0		// 12 brk (ENOSYS)
DATA darwin_syscall_table+0x034(SB)/4, $0x200002E	// 13 rt_sigaction
DATA darwin_syscall_table+0x038(SB)/4, $0x2000030	// 14 rt_sigprocmask
DATA darwin_syscall_table+0x03c(SB)/4, $0		// 15 rt_sigreturn (ENOSYS)

// Linux 0x10-0x1f
DATA darwin_syscall_table+0x040(SB)/4, $0x2000036	// 16 ioctl
DATA darwin_syscall_table+0x044(SB)/4, $0x2000099	// 17 pread64
DATA darwin_syscall_table+0x048(SB)/4, $0x200009A	// 18 pwrite64
DATA darwin_syscall_table+0x04c(SB)/4, $0x2000078	// 19 readv
DATA darwin_syscall_table+0x050(SB)/4, $0x2000079	// 20 writev
DATA darwin_syscall_table+0x054(SB)/4, $0x2000021	// 21 access
DATA darwin_syscall_table+0x058(SB)/4, $0x200002A	// 22 pipe
DATA darwin_syscall_table+0x05c(SB)/4, $0x200005D	// 23 select
DATA darwin_syscall_table+0x060(SB)/4, $0x2000150	// 24 sched_yield → Darwin 336
DATA darwin_syscall_table+0x064(SB)/4, $0		// 25 mremap (ENOSYS)
DATA darwin_syscall_table+0x068(SB)/4, $0x2000041	// 26 msync
DATA darwin_syscall_table+0x06c(SB)/4, $0x200004E	// 27 mincore
DATA darwin_syscall_table+0x070(SB)/4, $0x200004B	// 28 madvise
DATA darwin_syscall_table+0x074(SB)/4, $0x2000109	// 29 shmget
DATA darwin_syscall_table+0x078(SB)/4, $0x2000106	// 30 shmat
DATA darwin_syscall_table+0x07c(SB)/4, $0x2000107	// 31 shmctl

// Linux 0x20-0x2f
DATA darwin_syscall_table+0x080(SB)/4, $0x2000029	// 32 dup
DATA darwin_syscall_table+0x084(SB)/4, $0x200005A	// 33 dup2
DATA darwin_syscall_table+0x088(SB)/4, $0		// 34 pause (ENOSYS)
DATA darwin_syscall_table+0x08c(SB)/4, $0x2000154	// 35 nanosleep → Darwin 340
DATA darwin_syscall_table+0x090(SB)/4, $0x2000056	// 36 getitimer
DATA darwin_syscall_table+0x094(SB)/4, $0		// 37 alarm (ENOSYS)
DATA darwin_syscall_table+0x098(SB)/4, $0x2000053	// 38 setitimer
DATA darwin_syscall_table+0x09c(SB)/4, $0x2000014	// 39 getpid
DATA darwin_syscall_table+0x0a0(SB)/4, $0		// 40 sendfile (ENOSYS)
DATA darwin_syscall_table+0x0a4(SB)/4, $0x2000061	// 41 socket
DATA darwin_syscall_table+0x0a8(SB)/4, $0x2000062	// 42 connect
DATA darwin_syscall_table+0x0ac(SB)/4, $0x200001E	// 43 accept
DATA darwin_syscall_table+0x0b0(SB)/4, $0x2000085	// 44 sendto
DATA darwin_syscall_table+0x0b4(SB)/4, $0x200001D	// 45 recvfrom
DATA darwin_syscall_table+0x0b8(SB)/4, $0x200001C	// 46 sendmsg
DATA darwin_syscall_table+0x0bc(SB)/4, $0x200001B	// 47 recvmsg

// Linux 0x30-0x3f
DATA darwin_syscall_table+0x0c0(SB)/4, $0x2000086	// 48 shutdown
DATA darwin_syscall_table+0x0c4(SB)/4, $0x2000068	// 49 bind
DATA darwin_syscall_table+0x0c8(SB)/4, $0x200006A	// 50 listen
DATA darwin_syscall_table+0x0cc(SB)/4, $0x2000020	// 51 getsockname
DATA darwin_syscall_table+0x0d0(SB)/4, $0x200001F	// 52 getpeername
DATA darwin_syscall_table+0x0d4(SB)/4, $0x2000087	// 53 socketpair
DATA darwin_syscall_table+0x0d8(SB)/4, $0x2000069	// 54 setsockopt
DATA darwin_syscall_table+0x0dc(SB)/4, $0x2000076	// 55 getsockopt
DATA darwin_syscall_table+0x0e0(SB)/4, $0		// 56 clone (ENOSYS)
DATA darwin_syscall_table+0x0e4(SB)/4, $0x2000002	// 57 fork
DATA darwin_syscall_table+0x0e8(SB)/4, $0x2000042	// 58 vfork
DATA darwin_syscall_table+0x0ec(SB)/4, $0x200003B	// 59 execve
DATA darwin_syscall_table+0x0f0(SB)/4, $0x2000001	// 60 exit
DATA darwin_syscall_table+0x0f4(SB)/4, $0x2000007	// 61 wait4
DATA darwin_syscall_table+0x0f8(SB)/4, $0x2000025	// 62 kill
DATA darwin_syscall_table+0x0fc(SB)/4, $0		// 63 uname (ENOSYS)

// Linux 0x40-0x4f
DATA darwin_syscall_table+0x100(SB)/4, $0x2000109	// 64 semget
DATA darwin_syscall_table+0x104(SB)/4, $0x2000100	// 65 semop
DATA darwin_syscall_table+0x108(SB)/4, $0x20000FE	// 66 semctl
DATA darwin_syscall_table+0x10c(SB)/4, $0x2000108	// 67 shmdt
DATA darwin_syscall_table+0x110(SB)/4, $0x2000103	// 68 msgget
DATA darwin_syscall_table+0x114(SB)/4, $0x2000104	// 69 msgsnd
DATA darwin_syscall_table+0x118(SB)/4, $0x2000105	// 70 msgrcv
DATA darwin_syscall_table+0x11c(SB)/4, $0x2000102	// 71 msgctl
DATA darwin_syscall_table+0x120(SB)/4, $0x200005C	// 72 fcntl
DATA darwin_syscall_table+0x124(SB)/4, $0x2000083	// 73 flock
DATA darwin_syscall_table+0x128(SB)/4, $0x200005F	// 74 fsync
DATA darwin_syscall_table+0x12c(SB)/4, $0x20000BB	// 75 fdatasync
DATA darwin_syscall_table+0x130(SB)/4, $0x20000C8	// 76 truncate
DATA darwin_syscall_table+0x134(SB)/4, $0x20000C9	// 77 ftruncate
DATA darwin_syscall_table+0x138(SB)/4, $0		// 78 getdents (ENOSYS)
DATA darwin_syscall_table+0x13c(SB)/4, $0		// 79 getcwd (ENOSYS)

// Linux 0x50-0x5f
DATA darwin_syscall_table+0x140(SB)/4, $0x200000C	// 80 chdir
DATA darwin_syscall_table+0x144(SB)/4, $0x200000D	// 81 fchdir
DATA darwin_syscall_table+0x148(SB)/4, $0x2000080	// 82 rename
DATA darwin_syscall_table+0x14c(SB)/4, $0x2000088	// 83 mkdir
DATA darwin_syscall_table+0x150(SB)/4, $0x2000089	// 84 rmdir
DATA darwin_syscall_table+0x154(SB)/4, $0		// 85 creat (ENOSYS)
DATA darwin_syscall_table+0x158(SB)/4, $0x2000009	// 86 link
DATA darwin_syscall_table+0x15c(SB)/4, $0x200000A	// 87 unlink
DATA darwin_syscall_table+0x160(SB)/4, $0x2000039	// 88 symlink
DATA darwin_syscall_table+0x164(SB)/4, $0x200003A	// 89 readlink
DATA darwin_syscall_table+0x168(SB)/4, $0x200000F	// 90 chmod
DATA darwin_syscall_table+0x16c(SB)/4, $0x200007C	// 91 fchmod
DATA darwin_syscall_table+0x170(SB)/4, $0x2000010	// 92 chown
DATA darwin_syscall_table+0x174(SB)/4, $0x200007B	// 93 fchown
DATA darwin_syscall_table+0x178(SB)/4, $0x200016C	// 94 lchown
DATA darwin_syscall_table+0x17c(SB)/4, $0x200003C	// 95 umask

// Linux 0x60-0x6f
DATA darwin_syscall_table+0x180(SB)/4, $0x2000074	// 96 gettimeofday
DATA darwin_syscall_table+0x184(SB)/4, $0x20000C2	// 97 getrlimit
DATA darwin_syscall_table+0x188(SB)/4, $0x2000075	// 98 getrusage
DATA darwin_syscall_table+0x18c(SB)/4, $0		// 99 sysinfo (ENOSYS)
DATA darwin_syscall_table+0x190(SB)/4, $0		// 100 times (ENOSYS)
DATA darwin_syscall_table+0x194(SB)/4, $0x200001A	// 101 ptrace
DATA darwin_syscall_table+0x198(SB)/4, $0x2000018	// 102 getuid
DATA darwin_syscall_table+0x19c(SB)/4, $0		// 103 syslog (ENOSYS)
DATA darwin_syscall_table+0x1a0(SB)/4, $0x200002F	// 104 getgid
DATA darwin_syscall_table+0x1a4(SB)/4, $0x2000017	// 105 setuid
DATA darwin_syscall_table+0x1a8(SB)/4, $0x20000B5	// 106 setgid
DATA darwin_syscall_table+0x1ac(SB)/4, $0x2000019	// 107 geteuid
DATA darwin_syscall_table+0x1b0(SB)/4, $0x200002B	// 108 getegid
DATA darwin_syscall_table+0x1b4(SB)/4, $0x2000052	// 109 setpgid
DATA darwin_syscall_table+0x1b8(SB)/4, $0x2000027	// 110 getppid
DATA darwin_syscall_table+0x1bc(SB)/4, $0x2000136	// 111 getsid

// Linux 0x70-0x7f
DATA darwin_syscall_table+0x1c0(SB)/4, $0x2000093	// 112 setsid
DATA darwin_syscall_table+0x1c4(SB)/4, $0x200007E	// 113 setreuid
DATA darwin_syscall_table+0x1c8(SB)/4, $0x200007F	// 114 setregid
DATA darwin_syscall_table+0x1cc(SB)/4, $0x200004F	// 115 getgroups
DATA darwin_syscall_table+0x1d0(SB)/4, $0x2000050	// 116 setgroups
DATA darwin_syscall_table+0x1d4(SB)/4, $0		// 117 setresuid (ENOSYS)
DATA darwin_syscall_table+0x1d8(SB)/4, $0		// 118 getresuid (ENOSYS)
DATA darwin_syscall_table+0x1dc(SB)/4, $0		// 119 setresgid (ENOSYS)
DATA darwin_syscall_table+0x1e0(SB)/4, $0		// 120 getresgid (ENOSYS)
DATA darwin_syscall_table+0x1e4(SB)/4, $0x2000097	// 121 getpgid
DATA darwin_syscall_table+0x1e8(SB)/4, $0		// 122 setfsuid (ENOSYS)
DATA darwin_syscall_table+0x1ec(SB)/4, $0		// 123 setfsgid (ENOSYS)
DATA darwin_syscall_table+0x1f0(SB)/4, $0x2000136	// 124 getsid
DATA darwin_syscall_table+0x1f4(SB)/4, $0		// 125 capget (ENOSYS)
DATA darwin_syscall_table+0x1f8(SB)/4, $0		// 126 capset (ENOSYS)
DATA darwin_syscall_table+0x1fc(SB)/4, $0x2000035	// 127 sigaltstack

// Linux 0x80-0x8f
DATA darwin_syscall_table+0x200(SB)/4, $0		// 128 rt_sigtimedwait (ENOSYS)
DATA darwin_syscall_table+0x204(SB)/4, $0		// 129 rt_sigqueueinfo (ENOSYS)
DATA darwin_syscall_table+0x208(SB)/4, $0x200006F	// 130 rt_sigsuspend
DATA darwin_syscall_table+0x20c(SB)/4, $0x2000035	// 131 sigaltstack
DATA darwin_syscall_table+0x210(SB)/4, $0x200000E	// 132 mknod
DATA darwin_syscall_table+0x214(SB)/4, $0		// 133 mknodat (ENOSYS)
DATA darwin_syscall_table+0x218(SB)/4, $0x20001DB	// 134 mkdirat
DATA darwin_syscall_table+0x21c(SB)/4, $0x20001D8	// 135 unlinkat
DATA darwin_syscall_table+0x220(SB)/4, $0x20001DA	// 136 symlinkat
DATA darwin_syscall_table+0x224(SB)/4, $0x20001D7	// 137 linkat
DATA darwin_syscall_table+0x228(SB)/4, $0x20001D1	// 138 renameat
DATA darwin_syscall_table+0x22c(SB)/4, $0		// 139 umask2 (ENOSYS)
DATA darwin_syscall_table+0x230(SB)/4, $0x20001F4	// 140 getrandom (getentropy)
DATA darwin_syscall_table+0x234(SB)/4, $0x20001D2	// 141 faccessat
DATA darwin_syscall_table+0x238(SB)/4, $0x200000C	// 142 chdir (x32)
DATA darwin_syscall_table+0x23c(SB)/4, $0x20001D3	// 143 fchmodat
DATA darwin_syscall_table+0x240(SB)/4, $0x20001D4	// 144 fchownat

// Linux 0x90-0x9f
DATA darwin_syscall_table+0x244(SB)/4, $0x20001CF	// 145 openat
DATA darwin_syscall_table+0x248(SB)/4, $0x20001D5	// 146 fstatat
DATA darwin_syscall_table+0x24c(SB)/4, $0		// 147 futimesat (ENOSYS)
DATA darwin_syscall_table+0x250(SB)/4, $0x20001D8	// 148 unlinkat (alias)
DATA darwin_syscall_table+0x254(SB)/4, $0x20001D1	// 149 renameat2
DATA darwin_syscall_table+0x258(SB)/4, $0		// 150 fchmodat2 (ENOSYS)
DATA darwin_syscall_table+0x25c(SB)/4, $0x200002A	// 151 pipe2
DATA darwin_syscall_table+0x260(SB)/4, $0x200005A	// 152 dup3
DATA darwin_syscall_table+0x264(SB)/4, $0x200002A	// 153 pipe
DATA darwin_syscall_table+0x268(SB)/4, $0		// 154 inotify_init1 (ENOSYS)
DATA darwin_syscall_table+0x26c(SB)/4, $0x200021C	// 155 preadv
DATA darwin_syscall_table+0x270(SB)/4, $0x200021D	// 156 pwritev
DATA darwin_syscall_table+0x274(SB)/4, $0x20001D9	// 157 readlinkat
DATA darwin_syscall_table+0x278(SB)/4, $0x20001D3	// 158 fchmodat
DATA darwin_syscall_table+0x27c(SB)/4, $0x2000153	// 159 fstat
DATA darwin_syscall_table+0x280(SB)/4, $0x2000024	// 160 sync
DATA darwin_syscall_table+0x284(SB)/4, $0x200005F	// 161 fsync
DATA darwin_syscall_table+0x288(SB)/4, $0x20000BB	// 162 fdatasync
DATA darwin_syscall_table+0x28c(SB)/4, $0		// 163 sync_file_range (ENOSYS)
DATA darwin_syscall_table+0x290(SB)/4, $0		// 164 timerfd_create (ENOSYS)
DATA darwin_syscall_table+0x294(SB)/4, $0		// 165 utimensat (ENOSYS)
DATA darwin_syscall_table+0x298(SB)/4, $0		// 166 acct (ENOSYS)
DATA darwin_syscall_table+0x29c(SB)/4, $0		// 167 capget (ENOSYS)
DATA darwin_syscall_table+0x2a0(SB)/4, $0		// 168 signalfd (ENOSYS)
DATA darwin_syscall_table+0x2a4(SB)/4, $0		// 169 eventfd (ENOSYS)
DATA darwin_syscall_table+0x2a8(SB)/4, $0		// 170 timerfd_settime (ENOSYS)
DATA darwin_syscall_table+0x2ac(SB)/4, $0		// 171 timerfd_gettime (ENOSYS)
DATA darwin_syscall_table+0x2b0(SB)/4, $0x200018A	// 172 pselect6
DATA darwin_syscall_table+0x2b4(SB)/4, $0x20000E6	// 173 ppoll
DATA darwin_syscall_table+0x2b8(SB)/4, $0		// 174 epoll_ctl (ENOSYS)
DATA darwin_syscall_table+0x2bc(SB)/4, $0		// 175 epoll_create1 (ENOSYS)
DATA darwin_syscall_table+0x2c0(SB)/4, $0		// 176 epoll_pwait (ENOSYS)
DATA darwin_syscall_table+0x2c4(SB)/4, $0x200001E	// 177 accept4

// Linux 0xb0-0xcf (entries 178-207)
DATA darwin_syscall_table+0x2c8(SB)/4, $0		// 178 (ENOSYS)
DATA darwin_syscall_table+0x2cc(SB)/4, $0		// 179 (ENOSYS)
DATA darwin_syscall_table+0x2d0(SB)/4, $0		// 180 (ENOSYS)
DATA darwin_syscall_table+0x2d4(SB)/4, $0		// 181 (ENOSYS)
DATA darwin_syscall_table+0x2d8(SB)/4, $0		// 182 (ENOSYS)
DATA darwin_syscall_table+0x2dc(SB)/4, $0		// 183 (ENOSYS)
DATA darwin_syscall_table+0x2e0(SB)/4, $0		// 184 (ENOSYS)
DATA darwin_syscall_table+0x2e4(SB)/4, $0		// 185 (ENOSYS)
DATA darwin_syscall_table+0x2e8(SB)/4, $0		// 186 (ENOSYS)
DATA darwin_syscall_table+0x2ec(SB)/4, $0		// 187 (ENOSYS)
DATA darwin_syscall_table+0x2f0(SB)/4, $0		// 188 (ENOSYS)
DATA darwin_syscall_table+0x2f4(SB)/4, $0		// 189 (ENOSYS)
DATA darwin_syscall_table+0x2f8(SB)/4, $0		// 190 (ENOSYS)
DATA darwin_syscall_table+0x2fc(SB)/4, $0		// 191 (ENOSYS)
DATA darwin_syscall_table+0x300(SB)/4, $0		// 192 (ENOSYS)
DATA darwin_syscall_table+0x304(SB)/4, $0		// 193 (ENOSYS)
DATA darwin_syscall_table+0x308(SB)/4, $0		// 194 (ENOSYS)
DATA darwin_syscall_table+0x30c(SB)/4, $0		// 195 (ENOSYS)
DATA darwin_syscall_table+0x310(SB)/4, $0		// 196 (ENOSYS)
DATA darwin_syscall_table+0x314(SB)/4, $0		// 197 (ENOSYS)
DATA darwin_syscall_table+0x318(SB)/4, $0		// 198 (ENOSYS)
DATA darwin_syscall_table+0x31c(SB)/4, $0		// 199 (ENOSYS)
DATA darwin_syscall_table+0x320(SB)/4, $0		// 200 (ENOSYS)
DATA darwin_syscall_table+0x324(SB)/4, $0		// 201 (ENOSYS)
DATA darwin_syscall_table+0x328(SB)/4, $0		// 202 (ENOSYS)
DATA darwin_syscall_table+0x32c(SB)/4, $0		// 203 (ENOSYS)
DATA darwin_syscall_table+0x330(SB)/4, $0		// 204 (ENOSYS)
DATA darwin_syscall_table+0x334(SB)/4, $0		// 205 (ENOSYS)
DATA darwin_syscall_table+0x338(SB)/4, $0		// 206 (ENOSYS)
DATA darwin_syscall_table+0x33c(SB)/4, $0		// 207 (ENOSYS)

// Linux 0xd0-0xef (entries 208-239)
DATA darwin_syscall_table+0x340(SB)/4, $0		// 208 (ENOSYS)
DATA darwin_syscall_table+0x344(SB)/4, $0		// 209 (ENOSYS)
DATA darwin_syscall_table+0x348(SB)/4, $0x200003B	// 210 execveat
DATA darwin_syscall_table+0x34c(SB)/4, $0		// 211 userfaultfd (ENOSYS)
DATA darwin_syscall_table+0x350(SB)/4, $0		// 212 membarrier (ENOSYS)
DATA darwin_syscall_table+0x354(SB)/4, $0		// 213 mlock2 (ENOSYS)
DATA darwin_syscall_table+0x358(SB)/4, $0		// 214 copy_file_range (ENOSYS)
DATA darwin_syscall_table+0x35c(SB)/4, $0x200021C	// 215 preadv2
DATA darwin_syscall_table+0x360(SB)/4, $0x200021D	// 216 pwritev2
DATA darwin_syscall_table+0x364(SB)/4, $0		// 217 pkey_mprotect (ENOSYS)
DATA darwin_syscall_table+0x368(SB)/4, $0		// 218 (ENOSYS)
DATA darwin_syscall_table+0x36c(SB)/4, $0		// 219 (ENOSYS)
DATA darwin_syscall_table+0x370(SB)/4, $0		// 220 (ENOSYS)
DATA darwin_syscall_table+0x374(SB)/4, $0		// 221 (ENOSYS)
DATA darwin_syscall_table+0x378(SB)/4, $0		// 222 (ENOSYS)
DATA darwin_syscall_table+0x37c(SB)/4, $0		// 223 (ENOSYS)
DATA darwin_syscall_table+0x380(SB)/4, $0x2000074	// 224 clock_gettime
DATA darwin_syscall_table+0x384(SB)/4, $0x2000074	// 225 clock_settime
DATA darwin_syscall_table+0x388(SB)/4, $0x2000056	// 226 clock_gettime (getitimer)
DATA darwin_syscall_table+0x38c(SB)/4, $0x2000053	// 227 clock_nanosleep (setitimer)
DATA darwin_syscall_table+0x390(SB)/4, $0		// 228 (ENOSYS)
DATA darwin_syscall_table+0x394(SB)/4, $0		// 229 (ENOSYS)
DATA darwin_syscall_table+0x398(SB)/4, $0		// 230 (ENOSYS)
DATA darwin_syscall_table+0x39c(SB)/4, $0		// 231 (ENOSYS)
DATA darwin_syscall_table+0x3a0(SB)/4, $0		// 232 (ENOSYS)
DATA darwin_syscall_table+0x3a4(SB)/4, $0		// 233 (ENOSYS)
DATA darwin_syscall_table+0x3a8(SB)/4, $0		// 234 (ENOSYS)
DATA darwin_syscall_table+0x3ac(SB)/4, $0		// 235 (ENOSYS)
DATA darwin_syscall_table+0x3b0(SB)/4, $0		// 236 (ENOSYS)
DATA darwin_syscall_table+0x3b4(SB)/4, $0		// 237 (ENOSYS)
DATA darwin_syscall_table+0x3b8(SB)/4, $0		// 238 (ENOSYS)
DATA darwin_syscall_table+0x3bc(SB)/4, $0		// 239 (ENOSYS)

// Linux 0xf0-0xff (entries 240-255)
DATA darwin_syscall_table+0x3c0(SB)/4, $0		// 240 (ENOSYS)
DATA darwin_syscall_table+0x3c4(SB)/4, $0		// 241 (ENOSYS)
DATA darwin_syscall_table+0x3c8(SB)/4, $0		// 242 (ENOSYS)
DATA darwin_syscall_table+0x3cc(SB)/4, $0		// 243 (ENOSYS)
DATA darwin_syscall_table+0x3d0(SB)/4, $0		// 244 (ENOSYS)
DATA darwin_syscall_table+0x3d4(SB)/4, $0		// 245 (ENOSYS)
DATA darwin_syscall_table+0x3d8(SB)/4, $0		// 246 (ENOSYS)
DATA darwin_syscall_table+0x3dc(SB)/4, $0		// 247 (ENOSYS)
DATA darwin_syscall_table+0x3e0(SB)/4, $0		// 248 (ENOSYS)
DATA darwin_syscall_table+0x3e4(SB)/4, $0		// 249 (ENOSYS)
DATA darwin_syscall_table+0x3e8(SB)/4, $0		// 250 (ENOSYS)
DATA darwin_syscall_table+0x3ec(SB)/4, $0		// 251 (ENOSYS)
DATA darwin_syscall_table+0x3f0(SB)/4, $0		// 252 (ENOSYS)
DATA darwin_syscall_table+0x3f4(SB)/4, $0		// 253 (ENOSYS)
DATA darwin_syscall_table+0x3f8(SB)/4, $0		// 254 (ENOSYS)
DATA darwin_syscall_table+0x3fc(SB)/4, $0		// 255 (ENOSYS)

// Linux 0x100-0x147 (entries 256-295)
DATA darwin_syscall_table+0x400(SB)/4, $0		// 256 (ENOSYS)
DATA darwin_syscall_table+0x404(SB)/4, $0x20001CF	// 257 openat → Darwin 463
DATA darwin_syscall_table+0x408(SB)/4, $0		// 258 (ENOSYS)
DATA darwin_syscall_table+0x40c(SB)/4, $0		// 259 (ENOSYS)
DATA darwin_syscall_table+0x410(SB)/4, $0		// 260 (ENOSYS)
DATA darwin_syscall_table+0x414(SB)/4, $0x20001D5	// 261 newfstatat
DATA darwin_syscall_table+0x418(SB)/4, $0x20001D8	// 262 unlinkat
DATA darwin_syscall_table+0x41c(SB)/4, $0x20001D1	// 263 renameat
DATA darwin_syscall_table+0x420(SB)/4, $0x20001DB	// 264 mkdirat
DATA darwin_syscall_table+0x424(SB)/4, $0x20001D4	// 265 fchownat
DATA darwin_syscall_table+0x428(SB)/4, $0x20001D3	// 266 fchmodat
DATA darwin_syscall_table+0x42c(SB)/4, $0		// 267 (ENOSYS)
DATA darwin_syscall_table+0x430(SB)/4, $0		// 268 (ENOSYS)
DATA darwin_syscall_table+0x434(SB)/4, $0x20001D2	// 269 faccessat → Darwin 466
DATA darwin_syscall_table+0x438(SB)/4, $0		// 270 (ENOSYS)
DATA darwin_syscall_table+0x43c(SB)/4, $0		// 271 (ENOSYS)
DATA darwin_syscall_table+0x440(SB)/4, $0		// 272 (ENOSYS)
DATA darwin_syscall_table+0x444(SB)/4, $0		// 273 (ENOSYS)
DATA darwin_syscall_table+0x448(SB)/4, $0		// 274 (ENOSYS)
DATA darwin_syscall_table+0x44c(SB)/4, $0		// 275 (ENOSYS)
DATA darwin_syscall_table+0x450(SB)/4, $0		// 276 (ENOSYS)
DATA darwin_syscall_table+0x454(SB)/4, $0		// 277 (ENOSYS)
DATA darwin_syscall_table+0x458(SB)/4, $0		// 278 (ENOSYS)
DATA darwin_syscall_table+0x45c(SB)/4, $0		// 279 (ENOSYS)
DATA darwin_syscall_table+0x460(SB)/4, $0		// 280 (ENOSYS)
DATA darwin_syscall_table+0x464(SB)/4, $0		// 281 (ENOSYS)
DATA darwin_syscall_table+0x468(SB)/4, $0		// 282 (ENOSYS)
DATA darwin_syscall_table+0x46c(SB)/4, $0		// 283 (ENOSYS)
DATA darwin_syscall_table+0x470(SB)/4, $0		// 284 (ENOSYS)
DATA darwin_syscall_table+0x474(SB)/4, $0		// 285 (ENOSYS)
DATA darwin_syscall_table+0x478(SB)/4, $0		// 286 (ENOSYS)
DATA darwin_syscall_table+0x47c(SB)/4, $0		// 287 (ENOSYS)
DATA darwin_syscall_table+0x480(SB)/4, $0		// 288 (ENOSYS)
DATA darwin_syscall_table+0x484(SB)/4, $0		// 289 (ENOSYS)
DATA darwin_syscall_table+0x488(SB)/4, $0		// 290 (ENOSYS)
DATA darwin_syscall_table+0x48c(SB)/4, $0		// 291 (ENOSYS)
DATA darwin_syscall_table+0x490(SB)/4, $0		// 292 (ENOSYS)
DATA darwin_syscall_table+0x494(SB)/4, $0x200002A	// 293 pipe2 → Darwin 42
DATA darwin_syscall_table+0x498(SB)/4, $0		// 294 (ENOSYS)
DATA darwin_syscall_table+0x49c(SB)/4, $0		// 295 (ENOSYS)
GLOBL darwin_syscall_table(SB), RODATA, $0x4A4
