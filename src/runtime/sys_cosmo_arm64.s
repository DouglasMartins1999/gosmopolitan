// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

//
// System calls and other sys.stuff for arm64, Cosmopolitan
// On Linux: uses direct SVC with Linux conventions
// On macOS: uses Syslib function pointers (passed by APE loader via x15)
//

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_arm64.h"

#define AT_FDCWD -100

#define CLOCK_REALTIME 0
#define CLOCK_MONOTONIC 1
#define CLOCK_MONOTONIC_DARWIN 6

// Linux ARM64 syscall numbers
#define SYS_exit		93
#define SYS_read		63
#define SYS_write		64
#define SYS_openat		56
#define SYS_close		57
#define SYS_pipe2		59
#define SYS_nanosleep		101
#define SYS_mmap		222
#define SYS_mprotect		226
#define SYS_munmap		215
#define SYS_setitimer		103
#define SYS_clone		220
#define SYS_sched_yield		124
#define SYS_rt_sigreturn	139
#define SYS_rt_sigaction	134
#define SYS_rt_sigprocmask	135
#define SYS_sigaltstack		132
#define SYS_madvise		233
#define SYS_mincore		232
#define SYS_getpid		172
#define SYS_gettid		178
#define SYS_kill		129
#define SYS_tgkill		131
#define SYS_futex		98
#define SYS_sched_getaffinity	123
#define SYS_exit_group		94
#define SYS_clock_gettime	113
#define SYS_faccessat		48
#define SYS_socket		198
#define SYS_connect		203
#define SYS_brk			214
#define SYS_timer_create	107
#define SYS_timer_settime	110
#define SYS_timer_delete	111

// macOS ARM64 syscall numbers
#define SYS_darwin_exit			1
#define SYS_darwin_fork			2
#define SYS_darwin_read			3
#define SYS_darwin_write		4
#define SYS_darwin_open			5
#define SYS_darwin_close		6
#define SYS_darwin_wait4			7
#define SYS_darwin_link			9
#define SYS_darwin_unlink		10
#define SYS_darwin_chdir			12
#define SYS_darwin_fchdir		13
#define SYS_darwin_mknod			14
#define SYS_darwin_chmod			15
#define SYS_darwin_chown			16
#define SYS_darwin_getfsstat		18
#define SYS_darwin_getpid		20
#define SYS_darwin_setuid		23
#define SYS_darwin_getuid		24
#define SYS_darwin_geteuid		25
#define SYS_darwin_getgid		43
#define SYS_darwin_getegid		43
#define SYS_darwin_ioctl			54
#define SYS_darwin_sigaltstack	53
#define SYS_darwin_dup2			90
#define SYS_darwin_fcntl		92
#define SYS_darwin_socket		97
#define SYS_darwin_connect		98
#define SYS_darwin_bind			104
#define SYS_darwin_setsockopt	105
#define SYS_darwin_listen		106
#define SYS_darwin_accept		30
#define SYS_darwin_getsockname	32
#define SYS_darwin_getsockopt	118
#define SYS_darwin_sigaction		46
#define SYS_darwin_sigprocmask	48
#define SYS_darwin_kill			37
#define SYS_darwin_pipe			42
#define SYS_darwin_brk			45
#define SYS_darwin_mmap			197
#define SYS_darwin_mprotect		74
#define SYS_darwin_munmap		73
#define SYS_darwin_madvise		75
#define SYS_darwin_clock_gettime	115
#define SYS_darwin_nanosleep		340
#define SYS_darwin_thread_selfid	286
#define SYS_darwin_sched_yield	281
#define SYS_darwin_faccessat		336
#define SYS_darwin_setitimer	83
#define SYS_darwin_mincore		78

// Host OS values (from libc/dce.h)
// Host OS bit flags — must match runtime/cosmo_hostos.go and cosmo.HOSTXNU.
#define _HOSTXNU		8

// Offsets within the Darwin loader Syslib table.
// See ape/loader_syslib.h struct Syslib for the canonical field layout.
// Each function pointer is 8 bytes on arm64.
//
//   Offset  Field
//   ------  -----
//   24      clock_gettime
//   32      nanosleep
//   72      pthread_create
//   80      pthread_exit
//   88      pthread_kill
//   96      pthread_sigmask
//   112     dispatch_semaphore_create
//   120     dispatch_semaphore_signal
//   128     dispatch_semaphore_wait
//   136     dispatch_walltime
//   152     dispatch_release
//   272     sigaction
//   296     sigaltstack
//   424     sysctlbyname
#define SYSLIB_CLOCK_GETTIME	24
#define SYSLIB_NANOSLEEP	32
#define SYSLIB_PTHREAD_CREATE	72
#define SYSLIB_PTHREAD_KILL	88
#define SYSLIB_PTHREAD_SIGMASK	96
#define SYSLIB_DISPATCH_SEMAPHORE_CREATE 112
#define SYSLIB_DISPATCH_SEMAPHORE_SIGNAL 120
#define SYSLIB_DISPATCH_SEMAPHORE_WAIT 128
#define SYSLIB_DISPATCH_WALLTIME 136
#define SYSLIB_DISPATCH_RELEASE 152
#define SYSLIB_SIGACTION	272
#define SYSLIB_SIGALTSTACK	296
#define SYSLIB_SYSCTLBYNAME 424

// Helper: check if running on macOS
// Returns 1 in R10 if macOS, 0 if Linux
TEXT runtime·isDarwin(SB),NOSPLIT|NOFRAME,$0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	CSET	NE, R10
	RET

// macOS ARM64 syscall convention: syscall number in X16, SVC #0x80
// On error: carry flag set, R0 = errno
// On success: carry flag clear, R0 = result

TEXT runtime·exit(SB),NOSPLIT|NOFRAME,$0-4
	MOVW	code+0(FP), R0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_exit
	MOVD	$SYS_darwin_exit, R16
	WORD	$0xd4001001	// SVC #0x80
	RET
linux_exit:
	MOVD	$SYS_exit_group, R8
	SVC
	RET

// func exitThread(wait *atomic.Uint32)
TEXT runtime·exitThread(SB),NOSPLIT|NOFRAME,$0-8
	MOVD	wait+0(FP), R0
	// We're done using the stack.
	MOVW	$0, R1
	STLRW	R1, (R0)
	MOVW	$0, R0	// exit code
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_exitthread
	// macOS: exit via raw syscall
	MOVD	$0, R0
	MOVD	$SYS_darwin_exit, R16
	WORD	$0xd4001001
	RET
linux_exitthread:
	MOVD	$SYS_exit, R8
	SVC
	JMP	0(PC)

TEXT runtime·open(SB),NOSPLIT|NOFRAME,$0-20
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_open
	// macOS: open via raw syscall
	MOVD	$AT_FDCWD, R0
	MOVD	name+0(FP), R1
	MOVW	mode+8(FP), R2
	MOVW	perm+12(FP), R3
	MOVD	$SYS_darwin_open, R16
	WORD	$0xd4001001
	B	open_done
linux_open:
	MOVD	$AT_FDCWD, R0
	MOVD	name+0(FP), R1
	MOVW	mode+8(FP), R2
	MOVW	perm+12(FP), R3
	MOVD	$SYS_openat, R8
	SVC
open_done:
	CMN	$4095, R0
	BCC	done
	MOVW	$-1, R0
done:
	MOVW	R0, ret+16(FP)
	RET

TEXT runtime·closefd(SB),NOSPLIT|NOFRAME,$0-12
	MOVW	fd+0(FP), R0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_close
	// macOS: close via raw syscall
	MOVD	$SYS_darwin_close, R16
	WORD	$0xd4001001
	B	close_done
linux_close:
	MOVD	$SYS_close, R8
	SVC
close_done:
	CMN	$4095, R0
	BCC	done
	MOVW	$-1, R0
done:
	MOVW	R0, ret+8(FP)
	RET

TEXT runtime·write1(SB),NOSPLIT|NOFRAME,$0-28
	MOVD	fd+0(FP), R0
	MOVD	p+8(FP), R1
	MOVW	n+16(FP), R2
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_write
	// macOS: write via raw syscall
	MOVD	$SYS_darwin_write, R16
	WORD	$0xd4001001
	BCS	write1_darwin_err
	B	write_done
write1_darwin_err:
	NEG	R0, R0
	B	write_done
linux_write:
	MOVD	$SYS_write, R8
	SVC
write_done:
	MOVW	R0, ret+24(FP)
	RET

TEXT runtime·read(SB),NOSPLIT|NOFRAME,$0-28
	MOVW	fd+0(FP), R0
	MOVD	p+8(FP), R1
	MOVW	n+16(FP), R2
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_read
	// macOS: read via raw syscall
	MOVD	$SYS_darwin_read, R16
	WORD	$0xd4001001
	BCS	read_darwin_err
	B	read_done
read_darwin_err:
	// Darwin reports errors with the carry flag set and the errno in R0.
	// Return -errno, matching the amd64 convention; otherwise EAGAIN (35)
	// would look like a successful 35-byte read.
	NEG	R0, R0
	B	read_done
linux_read:
	MOVD	$SYS_read, R8
	SVC
read_done:
	MOVW	R0, ret+24(FP)
	RET

TEXT runtime·fcntl(SB),NOSPLIT|NOFRAME,$0-20
	MOVW	fd+0(FP), R0
	MOVW	cmd+4(FP), R1
	MOVW	arg+8(FP), R2
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_fcntl
	MOVD	$SYS_darwin_fcntl, R16
	WORD	$0xd4001001
	BCS	darwin_fcntl_err
	MOVW	R0, ret+12(FP)
	MOVW	$0, R11
	MOVW	R11, errno+16(FP)
	RET
darwin_fcntl_err:
	MOVW	$-1, R11
	MOVW	R11, ret+12(FP)
	MOVW	R0, errno+16(FP)
	RET
linux_fcntl:
	MOVD	$25, R8
	SVC
	CMN	$4095, R0
	BCC	linux_fcntl_ok
	NEG	R0, R0
	MOVW	$-1, R11
	MOVW	R11, ret+12(FP)
	MOVW	R0, errno+16(FP)
	RET
linux_fcntl_ok:
	MOVW	R0, ret+12(FP)
	MOVW	$0, R11
	MOVW	R11, errno+16(FP)
	RET

// func pipe2(flags int32) (r, w int32, errno int32)
TEXT runtime·pipe2(SB),NOSPLIT|NOFRAME,$0-20
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_pipe
	// macOS: pipe(2) returns readfd in R0 and writefd in R1.
	MOVD	$SYS_darwin_pipe, R16
	WORD	$0xd4001001
	BCS	pipe_darwin_err
	MOVW	R0, r+8(FP)
	MOVW	R1, w+12(FP)
	MOVW	$0, R0
	B	pipe_done
pipe_darwin_err:
	NEG	R0, R0
	B	pipe_done
linux_pipe:
	MOVD	$r+8(FP), R0
	MOVW	flags+0(FP), R1
	MOVW	$SYS_pipe2, R8
	SVC
pipe_done:
	MOVW	R0, errno+16(FP)
	RET

TEXT runtime·usleep(SB),NOSPLIT,$24-4
	MOVWU	usec+0(FP), R3
	MOVD	R3, R5
	MOVW	$1000000, R4
	UDIV	R4, R3
	MOVD	R3, 8(RSP)
	MUL	R3, R4
	SUB	R4, R5
	MOVW	$1000, R4
	MUL	R4, R5
	MOVD	R5, 16(RSP)

	// nanosleep(&ts, 0)
	ADD	$8, RSP, R0
	MOVD	$0, R1
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_usleep
	// macOS: nanosleep via loader Syslib.
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_NANOSLEEP(R12), R16
	BL	(R16)
	RET
linux_usleep:
	MOVD	$SYS_nanosleep, R8
	SVC
	RET

TEXT runtime·gettid(SB),NOSPLIT,$0-4
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_gettid
	// macOS: thread_selfid via raw syscall
	MOVD	$SYS_darwin_thread_selfid, R16
	WORD	$0xd4001001
	MOVW	R0, ret+0(FP)
	RET
linux_gettid:
	MOVD	$SYS_gettid, R8
	SVC
	MOVW	R0, ret+0(FP)
	RET

TEXT runtime·raise(SB),NOSPLIT|NOFRAME,$0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_raise
	// macOS: kill(getpid(), sig) via raw syscalls
	MOVW	sig+0(FP), R19	// save signal
	MOVD	$SYS_darwin_getpid, R16
	WORD	$0xd4001001
	MOVW	R0, R0		// pid
	MOVW	R19, R1		// sig
	MOVD	$SYS_darwin_kill, R16
	WORD	$0xd4001001
	RET
linux_raise:
	MOVD	$SYS_getpid, R8
	SVC
	MOVW	R0, R19
	MOVD	$SYS_gettid, R8
	SVC
	MOVW	R0, R1	// arg 2 tid
	MOVW	R19, R0	// arg 1 pid
	MOVW	sig+0(FP), R2	// arg 3
	MOVD	$SYS_tgkill, R8
	SVC
	RET

TEXT runtime·raiseproc(SB),NOSPLIT|NOFRAME,$0
	MOVW	sig+0(FP), R19	// save signal
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_raiseproc
	// macOS: kill(getpid(), sig) via raw syscalls
	MOVD	$SYS_darwin_getpid, R16
	WORD	$0xd4001001
	MOVW	R0, R0		// pid
	MOVW	R19, R1		// sig
	MOVD	$SYS_darwin_kill, R16
	WORD	$0xd4001001
	RET
linux_raiseproc:
	MOVD	$SYS_getpid, R8
	SVC
	MOVW	R0, R0		// arg 1 pid
	MOVW	R19, R1		// arg 2
	MOVD	$SYS_kill, R8
	SVC
	RET

TEXT ·getpid(SB),NOSPLIT|NOFRAME,$0-8
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_getpid
	// macOS: use Syslib (no getpid in Syslib, use syscall)
	MOVD	$SYS_darwin_getpid, R16
	SVC
	MOVD	R0, ret+0(FP)
	RET
linux_getpid:
	MOVD	$SYS_getpid, R8
	SVC
	MOVD	R0, ret+0(FP)
	RET

TEXT ·tgkill(SB),NOSPLIT,$0-24
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_tgkill
	// macOS: use pthread_kill(tid, sig)
	MOVD	tid+8(FP), R0
	MOVW	sig+16(FP), R1
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_PTHREAD_KILL(R12), R11
	BL	(R11)
	RET
linux_tgkill:
	MOVD	tgid+0(FP), R0
	MOVD	tid+8(FP), R1
	MOVD	sig+16(FP), R2
	MOVD	$SYS_tgkill, R8
	SVC
	RET

TEXT runtime·setitimer(SB),NOSPLIT|NOFRAME,$0-24
	MOVW	mode+0(FP), R0
	MOVD	new+8(FP), R1
	MOVD	old+16(FP), R2
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_setitimer
	MOVD	$SYS_darwin_setitimer, R16
	WORD	$0xd4001001
	RET
linux_setitimer:
	MOVD	$SYS_setitimer, R8
	SVC
	RET

TEXT runtime·mincore(SB),NOSPLIT|NOFRAME,$0-28
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVD	dst+16(FP), R2
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_mincore
	MOVD	$SYS_darwin_mincore, R16
	WORD	$0xd4001001
	MOVW	R0, ret+24(FP)
	RET
linux_mincore:
	MOVD	$SYS_mincore, R8
	SVC
	MOVW	R0, ret+24(FP)
	RET

// func walltime() (sec int64, nsec int32)
TEXT runtime·walltime(SB),NOSPLIT,$32-12
	MOVD	RSP, R20	// R20 is unchanged by C code
	MOVD	RSP, R1
	MOVD	LR, 24(RSP)	// BL into libSystem clobbers LR on arm64.

	MOVD	g_m(g), R21	// R21 = m

	// Set vdsoPC and vdsoSP for SIGPROF traceback.
	// Save the old values on stack and restore them on exit.
	MOVD	m_vdsoPC(R21), R2
	MOVD	m_vdsoSP(R21), R3
	MOVD	R2, 8(RSP)
	MOVD	R3, 16(RSP)

	MOVD	$ret-8(FP), R2 // caller's SP
	MOVD	LR, m_vdsoPC(R21)
	MOVD	R2, m_vdsoSP(R21)

	MOVD	m_curg(R21), R0
	CMP	g, R0
	BNE	noswitch

	MOVD	m_g0(R21), R3
	MOVD	(g_sched+gobuf_sp)(R3), R1	// Set RSP to g0 stack

noswitch:
	SUB	$16, R1
	BIC	$15, R1	// Align for C code
	MOVD	R1, RSP

	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_walltime
	// macOS: clock_gettime via loader Syslib
	MOVW	$CLOCK_REALTIME, R0
	MOVD	RSP, R1
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_CLOCK_GETTIME(R12), R11
	BL	(R11)
	B	walltime_done
linux_walltime:
	// Use syscall directly - Cosmopolitan supports clock_gettime
	MOVW	$CLOCK_REALTIME, R0
	MOVD	RSP, R1
	MOVD	$SYS_clock_gettime, R8
	SVC
walltime_done:
	MOVD	0(RSP), R3	// sec
	MOVD	8(RSP), R5	// nsec

	MOVD	R20, RSP	// restore SP
	// Restore vdsoPC, vdsoSP
	MOVD	16(RSP), R1
	MOVD	R1, m_vdsoSP(R21)
	MOVD	8(RSP), R1
	MOVD	R1, m_vdsoPC(R21)
	MOVD	24(RSP), LR

	MOVD	R3, sec+0(FP)
	MOVW	R5, nsec+8(FP)
	RET

TEXT runtime·nanotime1(SB),NOSPLIT,$32-8
	MOVD	RSP, R20	// R20 is unchanged by C code
	MOVD	RSP, R1
	MOVD	LR, 24(RSP)	// BL into libSystem clobbers LR on arm64.

	MOVD	g_m(g), R21	// R21 = m

	// Set vdsoPC and vdsoSP for SIGPROF traceback.
	MOVD	m_vdsoPC(R21), R2
	MOVD	m_vdsoSP(R21), R3
	MOVD	R2, 8(RSP)
	MOVD	R3, 16(RSP)

	MOVD	$ret-8(FP), R2 // caller's SP
	MOVD	LR, m_vdsoPC(R21)
	MOVD	R2, m_vdsoSP(R21)

	MOVD	m_curg(R21), R0
	CMP	g, R0
	BNE	noswitch

	MOVD	m_g0(R21), R3
	MOVD	(g_sched+gobuf_sp)(R3), R1	// Set RSP to g0 stack

noswitch:
	SUB	$16, R1
	BIC	$15, R1
	MOVD	R1, RSP

	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_nanotime
	// macOS: clock_gettime via loader Syslib with Darwin clock id.
	MOVW	$CLOCK_MONOTONIC_DARWIN, R0
	MOVD	RSP, R1
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_CLOCK_GETTIME(R12), R16
	BL	(R16)
	B	nanotime_done

linux_nanotime:
	// Use syscall directly
	MOVW	$CLOCK_MONOTONIC, R0
	MOVD	RSP, R1
	MOVD	$SYS_clock_gettime, R8
	SVC
nanotime_done:
	MOVD	0(RSP), R3	// sec
	MOVD	8(RSP), R5	// nsec

	MOVD	R20, RSP	// restore SP
	MOVD	16(RSP), R1
	MOVD	R1, m_vdsoSP(R21)
	MOVD	8(RSP), R1
	MOVD	R1, m_vdsoPC(R21)
	MOVD	24(RSP), LR

	// sec is in R3, nsec in R5
	// return nsec in R3
	MOVD	$1000000000, R4
	MUL	R4, R3
	ADD	R5, R3
	MOVD	R3, ret+0(FP)
	RET

TEXT runtime·rtsigprocmask(SB),NOSPLIT|NOFRAME,$0-28
	MOVW	how+0(FP), R0
	MOVD	new+8(FP), R1
	MOVD	old+16(FP), R2
	MOVW	size+24(FP), R3
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_sigprocmask
	// macOS: pthread_sigmask uses Darwin's constants and a 32-bit sigset_t.
	// Translate the Linux-style Cosmopolitan contract at the boundary.
	SUB	$32, RSP
	MOVD	old+16(FP), R19
	ADD	$1, R0	// cosmo 0/1/2 -> darwin 1/2/3
	CBZ	R1, sigprocmask_no_new
	MOVW	(R1), R3
	MOVW	R3, 24(RSP)
	ADD	$24, RSP, R1
sigprocmask_no_new:
	CBZ	R19, sigprocmask_no_old
	ADD	$28, RSP, R2
	B	sigprocmask_call
sigprocmask_no_old:
	MOVD	$0, R2
sigprocmask_call:
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_PTHREAD_SIGMASK(R12), R11
	BL	(R11)
	CBZ	R19, sigprocmask_done
	MOVW	28(RSP), R3
	MOVW	R3, (R19)
	MOVW	$0, R3
	MOVW	R3, 4(R19)
sigprocmask_done:
	ADD	$32, RSP
	CBNZ	R0, sigprocmask_fail
	RET
linux_sigprocmask:
	MOVD	$SYS_rt_sigprocmask, R8
	SVC
	CMN	$4095, R0
	BCC	done
sigprocmask_fail:
	MOVD	$0, R0
	MOVD	R0, (R0)	// crash
done:
	RET

TEXT runtime·rt_sigaction(SB),NOSPLIT|NOFRAME,$0-36
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_sigaction
	// macOS: sigaction via raw syscall
	MOVD	sig+0(FP), R0
	MOVD	new+8(FP), R1
	MOVD	old+16(FP), R2
	MOVD	$SYS_darwin_sigaction, R16
	WORD	$0xd4001001
	B	sigaction_done
linux_sigaction:
	MOVD	sig+0(FP), R0
	MOVD	new+8(FP), R1
	MOVD	old+16(FP), R2
	MOVD	size+24(FP), R3
	MOVD	$SYS_rt_sigaction, R8
	SVC
sigaction_done:
	MOVW	R0, ret+32(FP)
	RET

TEXT runtime·sigactionDarwinHost(SB),NOSPLIT|NOFRAME,$0-28
	MOVD	R30, R19		// save LR in callee-saved reg
	MOVW	sig+0(FP), R0
	MOVD	new+8(FP), R1
	MOVD	old+16(FP), R2
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_SIGACTION(R12), R11
	BL	(R11)
	MOVD	R19, R30		// restore LR
	MOVW	R0, ret+24(FP)
	RET

TEXT runtime·pthreadSigmaskDarwinHost(SB),NOSPLIT|NOFRAME,$0-28
	MOVD	R30, R19		// save LR in callee-saved reg
	MOVW	how+0(FP), R0
	MOVD	new+8(FP), R1
	MOVD	old+16(FP), R2
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_PTHREAD_SIGMASK(R12), R11
	BL	(R11)
	MOVD	R19, R30		// restore LR
	MOVW	R0, ret+24(FP)
	RET

TEXT runtime·sigfwd(SB),NOSPLIT,$0-32
	MOVW	sig+8(FP), R0
	MOVD	info+16(FP), R1
	MOVD	ctx+24(FP), R2
	MOVD	fn+0(FP), R11
	BL	(R11)
	RET

// Called from c-abi, R0: sig, R1: info, R2: cxt
TEXT runtime·sigtramp(SB),NOSPLIT|TOPFRAME,$176
	// Save callee-save registers in the case of signal forwarding.
	SAVE_R19_TO_R28(8*4)
	SAVE_F8_TO_F15(8*14)

	// this might be called in external code context,
	// where g is not set.
	// first save R0, because runtime·load_g will clobber it
	MOVW	R0, 8(RSP)
	MOVBU	runtime·iscgo(SB), R0
	CBZ	R0, 2(PC)
	BL	runtime·load_g(SB)

	// Restore signum to R0.
	MOVW	8(RSP), R0
	// R1 and R2 already contain info and ctx, respectively.
	MOVD	$runtime·sigtrampgo<ABIInternal>(SB), R3
	BL	(R3)

	// Restore callee-save registers.
	RESTORE_R19_TO_R28(8*4)
	RESTORE_F8_TO_F15(8*14)

	RET

TEXT runtime·cgoSigtramp(SB),NOSPLIT|NOFRAME,$0
	B	runtime·sigtramp(SB)

TEXT runtime·sysMmap(SB),NOSPLIT|NOFRAME,$0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_mmap
	// macOS raw syscall: number in X16, SVC #0x80
	// Success: carry clear, R0 = result
	// Error: carry set, R0 = errno (positive)
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVW	prot+16(FP), R2
	MOVW	flags+20(FP), R3
	MOVW	fd+24(FP), R4
	MOVW	off+28(FP), R5
	MOVD	$197, R16	// SYS_darwin_mmap
	WORD	$0xd4001001	// SVC #0x80
	BCS	mmap_macos_err	// carry set = error
	MOVD	R0, p+32(FP)
	MOVD	$0, R10
	MOVD	R10, err+40(FP)
	RET
mmap_macos_err:
	MOVD	$0, R10
	MOVD	R10, p+32(FP)
	MOVD	R0, err+40(FP)	// R0 = errno (positive)
	RET

linux_mmap:
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVW	prot+16(FP), R2
	MOVW	flags+20(FP), R3
	MOVW	fd+24(FP), R4
	MOVW	off+28(FP), R5
	MOVD	$SYS_mmap, R8
	SVC
	CMN	$4095, R0
	BCC	ok
	NEG	R0,R0
	MOVD	$0, R10
	MOVD	R10, p+32(FP)
	MOVD	R0, err+40(FP)
	RET
ok:
	MOVD	R0, p+32(FP)
	MOVD	$0, R10
	MOVD	R10, err+40(FP)
	RET

TEXT runtime·sysMunmap(SB),NOSPLIT|NOFRAME,$0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_munmap
	// macOS raw syscall
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVD	$73, R16	// SYS_darwin_munmap
	WORD	$0xd4001001	// SVC #0x80
	BCS	munmap_macos_err
	RET
munmap_macos_err:
	// munmap should not fail. If it does, crash.
	MOVD	$0, R0
	MOVD	R0, (R0)
	RET
linux_munmap:
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVD	$SYS_munmap, R8
	SVC
	CMN	$4095, R0
	BCC	cool
	MOVD	R0, 0xf0(R0)
cool:
	RET

TEXT runtime·madvise(SB),NOSPLIT|NOFRAME,$0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_madvise
	// macOS: use direct syscall
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVW	flags+16(FP), R2
	MOVD	$SYS_darwin_madvise, R16
	WORD	$0xd4001001	// SVC #0x80
	B	madvise_done
linux_madvise:
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVW	flags+16(FP), R2
	MOVD	$SYS_madvise, R8
	SVC
madvise_done:
	MOVW	R0, ret+24(FP)
	RET

TEXT runtime·mprotect(SB),NOSPLIT|NOFRAME,$0-24
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVW	prot+16(FP), R2
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_mprotect
	MOVD	$SYS_darwin_mprotect, R16
	WORD	$0xd4001001
	BCS	darwin_mprotect_err
	MOVW	R0, ret+20(FP)
	MOVW	$0, R11
	MOVW	R11, errno+24(FP)
	RET
darwin_mprotect_err:
	MOVW	$-1, R11
	MOVW	R11, ret+20(FP)
	MOVW	R0, errno+24(FP)
	RET
linux_mprotect:
	MOVD	$SYS_mprotect, R8
	SVC
	CMN	$4095, R0
	BCC	linux_mprotect_ok
	NEG	R0, R0
	MOVW	$-1, R11
	MOVW	R11, ret+20(FP)
	MOVW	R0, errno+24(FP)
	RET
linux_mprotect_ok:
	MOVW	R0, ret+20(FP)
	MOVW	$0, R11
	MOVW	R11, errno+24(FP)
	RET

// int64 futex(int32 *uaddr, int32 op, int32 val,
//	struct timespec *timeout, int32 *uaddr2, int32 val2);
TEXT runtime·futex(SB),NOSPLIT|NOFRAME,$0
	MOVD	addr+0(FP), R0
	MOVW	op+8(FP), R1
	MOVW	val+12(FP), R2
	MOVD	ts+16(FP), R3
	MOVD	addr2+24(FP), R4
	MOVW	val3+32(FP), R5
	MOVD	$SYS_futex, R8
	SVC
	MOVW	R0, ret+40(FP)
	RET

// int64 clone(int32 flags, void *stk, M *mp, G *gp, void (*fn)(void));
TEXT runtime·clone(SB),NOSPLIT|NOFRAME,$0
	MOVW	flags+0(FP), R0
	MOVD	stk+8(FP), R1

	// Copy mp, gp, fn off parent stack for use by child.
	MOVD	mp+16(FP), R10
	MOVD	gp+24(FP), R11
	MOVD	fn+32(FP), R12

	MOVD	R10, -8(R1)
	MOVD	R11, -16(R1)
	MOVD	R12, -24(R1)
	MOVD	$1234, R10
	MOVD	R10, -32(R1)

	MOVD	$SYS_clone, R8
	SVC

	// In parent, return.
	CMP	ZR, R0
	BEQ	child
	MOVW	R0, ret+40(FP)
	RET
child:

	// In child, on new stack.
	MOVD	-32(RSP), R10
	MOVD	$1234, R0
	CMP	R0, R10
	BEQ	good
	MOVD	$0, R0
	MOVD	R0, (R0)	// crash

good:
	// Initialize m->procid to Linux tid
	MOVD	$SYS_gettid, R8
	SVC

	MOVD	-24(RSP), R12     // fn
	MOVD	-16(RSP), R11     // g
	MOVD	-8(RSP), R10      // m

	CMP	$0, R10
	BEQ	nog
	CMP	$0, R11
	BEQ	nog

	MOVD	R0, m_procid(R10)

	// In child, set up new stack
	MOVD	R10, g_m(R11)
	MOVD	R11, g

nog:
	// Call fn
	MOVD	R12, R0
	BL	(R0)

	// It shouldn't return. If it does, exit that thread.
	MOVW	$111, R0
again:
	MOVD	$SYS_exit, R8
	SVC
	B	again	// keep exiting

TEXT runtime·sigaltstack(SB),NOSPLIT|NOFRAME,$0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_sigaltstack
	// macOS: use Syslib.sigaltstack and translate stack_t layout.
	// Read arguments before SUB (NOFRAME means FP-relative refs use SP+8).
	MOVD	new+0(FP), R19
	MOVD	old+8(FP), R20
	SUB	$80, RSP
	MOVD	R30, 64(RSP)	// save LR
	MOVD	R20, 72(RSP)	// save x20 (callee-saved, but Syslib may clobber)
	CBZ	R19, sigaltstack_no_new
	MOVD	0(R19), R3
	MOVD	R3, 0(RSP)	// ss_sp
	MOVD	16(R19), R4	// ss_size
	MOVW	8(R19), R5	// cosmo ss_flags
	MOVW	$0, R6
	TBZ	$1, R5, sigaltstack_new_flags_done
	MOVW	$4, R6		// Darwin SS_DISABLE
	CBNZ	R4, sigaltstack_new_flags_done
	MOVD	$32768, R4	// Darwin rejects SS_DISABLE with size == 0
sigaltstack_new_flags_done:
	MOVD	R4, 8(RSP)	// ss_size
	MOVW	R6, 16(RSP)	// ss_flags
	MOVD	RSP, R0
	B	sigaltstack_have_new
sigaltstack_no_new:
	MOVD	$0, R0
sigaltstack_have_new:
	CBZ	R20, sigaltstack_no_old
	ADD	$32, RSP, R1
	B	sigaltstack_call
sigaltstack_no_old:
	MOVD	$0, R1
sigaltstack_call:
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_SIGALTSTACK(R12), R11
	BL	(R11)
	MOVD	72(RSP), R20	// restore x20 (may have been clobbered by C)
	MOVD	64(RSP), R30	// restore LR (clobbered by BL)
	CBZ	R20, sigaltstack_restore_sp
	MOVD	32(RSP), R3
	MOVD	R3, 0(R20)
	MOVD	40(RSP), R4
	MOVD	R4, 16(R20)
	MOVW	48(RSP), R5
	MOVW	$0, R6
	TBZ	$2, R5, sigaltstack_old_flags_done
	MOVW	$2, R6		// Cosmopolitan SS_DISABLE
sigaltstack_old_flags_done:
	MOVW	R6, 8(R20)
sigaltstack_restore_sp:
	ADD	$80, RSP
	B	sigaltstack_done
linux_sigaltstack:
	MOVD	new+0(FP), R0
	MOVD	old+8(FP), R1
	MOVD	$SYS_sigaltstack, R8
	SVC
sigaltstack_done:
	CMN	$4095, R0
	BCC	ok
	MOVD	$0, R0
	MOVD	R0, (R0)	// crash
ok:
	RET

TEXT runtime·osyield(SB),NOSPLIT|NOFRAME,$0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_yield
	// macOS: sched_yield via raw syscall
	MOVD	$SYS_darwin_sched_yield, R16
	WORD	$0xd4001001
	RET
linux_yield:
	MOVD	$SYS_sched_yield, R8
	SVC
	RET

TEXT runtime·sched_getaffinity(SB),NOSPLIT|NOFRAME,$0
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_sched_getaffinity
	// macOS: sched_getaffinity not available, fill buffer with 0xFF
	MOVD	buf+16(FP), R0
	MOVD	len+8(FP), R1
	MOVW	$0xFF, R2
	MOVD	$0, R3
affinity_loop:
	CMP	R1, R3
	BGE	affinity_done
	MOVB	R2, (R0)(R3)
	ADD	$1, R3
	B	affinity_loop
affinity_done:
	MOVD	R1, ret+24(FP)
	RET

linux_sched_getaffinity:
	MOVD	pid+0(FP), R0
	MOVD	len+8(FP), R1
	MOVD	buf+16(FP), R2
	MOVD	$SYS_sched_getaffinity, R8
	SVC
	MOVW	R0, ret+24(FP)
	RET

// int access(const char *name, int mode)
TEXT runtime·access(SB),NOSPLIT,$0-20
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_access
	// macOS: use faccessat syscall
	MOVD	$AT_FDCWD, R0
	MOVD	name+0(FP), R1
	MOVW	mode+8(FP), R2
	MOVD	$SYS_darwin_faccessat, R16
	SVC
	B	access_done
linux_access:
	MOVD	$AT_FDCWD, R0
	MOVD	name+0(FP), R1
	MOVW	mode+8(FP), R2
	MOVD	$SYS_faccessat, R8
	SVC
access_done:
	MOVW	R0, ret+16(FP)
	RET

// int connect(int fd, const struct sockaddr *addr, socklen_t len)
TEXT runtime·connect(SB),NOSPLIT,$0-28
	MOVW	fd+0(FP), R0
	MOVD	addr+8(FP), R1
	MOVW	len+16(FP), R2
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_connect
	// macOS: use connect syscall
	MOVD	$SYS_darwin_connect, R16
	SVC
	B	connect_done
linux_connect:
	MOVD	$SYS_connect, R8
	SVC
connect_done:
	MOVW	R0, ret+24(FP)
	RET

// int socket(int domain, int typ, int prot)
TEXT runtime·socket(SB),NOSPLIT,$0-20
	MOVW	domain+0(FP), R0
	MOVW	typ+4(FP), R1
	MOVW	prot+8(FP), R2
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_socket
	// macOS: use socket syscall
	MOVD	$SYS_darwin_socket, R16
	SVC
	B	socket_done
linux_socket:
	MOVD	$SYS_socket, R8
	SVC
socket_done:
	MOVW	R0, ret+16(FP)
	RET

// func sbrk0() uintptr
TEXT runtime·sbrk0(SB),NOSPLIT,$0-8
	// Implemented as brk(NULL).
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	linux_brk
	// macOS: use brk syscall
	MOVD	$0, R0
	MOVD	$SYS_darwin_brk, R16
	SVC
	B	brk_done
linux_brk:
	MOVD	$0, R0
	MOVD	$SYS_brk, R8
	SVC
brk_done:
	MOVD	R0, ret+0(FP)
	RET

TEXT runtime·syslib_call2_trampoline<ABI0>(SB),NOSPLIT,$48
	MOVD	R30, 0(RSP)
	MOVD	R19, 8(RSP)
	MOVD	R0, R19
	MOVD	8(R19), R0
	MOVD	16(R19), R1
	MOVD	0(R19), R11
	BL	(R11)
	MOVD	R0, 24(R19)
	MOVD	8(RSP), R19
	MOVD	0(RSP), R30
	RET

GLOBL runtime·syslib_call2_trampoline_addr(SB), RODATA, $8
DATA runtime·syslib_call2_trampoline_addr(SB)/8, $runtime·syslib_call2_trampoline<ABI0>(SB)

TEXT runtime·syslib_call3_trampoline<ABI0>(SB),NOSPLIT,$48
	MOVD	R30, 0(RSP)
	MOVD	R19, 8(RSP)
	MOVD	R0, R19
	MOVD	8(R19), R0
	MOVD	16(R19), R1
	MOVD	24(R19), R2
	MOVD	0(R19), R11
	BL	(R11)
	MOVD	R0, 32(R19)
	MOVD	8(RSP), R19
	MOVD	0(RSP), R30
	RET

GLOBL runtime·syslib_call3_trampoline_addr(SB), RODATA, $8
DATA runtime·syslib_call3_trampoline_addr(SB)/8, $runtime·syslib_call3_trampoline<ABI0>(SB)

TEXT runtime·syslib_call6_trampoline<ABI0>(SB),NOSPLIT,$48
	MOVD	R30, 0(RSP)
	MOVD	R19, 8(RSP)
	MOVD	R0, R19
	MOVD	8(R19), R0
	MOVD	16(R19), R1
	MOVD	24(R19), R2
	MOVD	32(R19), R3
	MOVD	40(R19), R4
	MOVD	48(R19), R5
	MOVD	56(R19), R6
	MOVD	0(R19), R11
	BL	(R11)
	MOVD	R0, 64(R19)
	MOVD	8(RSP), R19
	MOVD	0(RSP), R30
	RET

GLOBL runtime·syslib_call6_trampoline_addr(SB), RODATA, $8
DATA runtime·syslib_call6_trampoline_addr(SB)/8, $runtime·syslib_call6_trampoline<ABI0>(SB)

// func cosmoDarwinClockGettimeABI(clock int32, ts *timespec) int64
TEXT runtime·cosmoDarwinClockGettimeABI(SB),NOSPLIT,$16-24
	MOVD	R30, 0(RSP)
	MOVW	clock+0(FP), R0
	MOVD	ts+8(FP), R1
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_CLOCK_GETTIME(R12), R16
	BL	(R16)
	MOVD	0(RSP), R30
	MOVD	R0, ret+16(FP)
	RET

// func cosmoDarwinNanosleepABI(req *timespec, rem *timespec) int64
TEXT runtime·cosmoDarwinNanosleepABI(SB),NOSPLIT,$16-24
	MOVD	R30, 0(RSP)
	MOVD	req+0(FP), R0
	MOVD	rem+8(FP), R1
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_NANOSLEEP(R12), R16
	BL	(R16)
	MOVD	0(RSP), R30
	MOVD	R0, ret+16(FP)
	RET

TEXT runtime·cosmo_darwin_dlsym_trampoline<ABI0>(SB),NOSPLIT,$48
	MOVD	R30, 0(RSP)
	MOVD	R19, 8(RSP)
	MOVD	R0, R19
	MOVD	0(R19), R0
	MOVD	8(R19), R1
	MOVD	runtime·cosmoDarwinDlsymFn(SB), R11
	BL	(R11)
	MOVD	R0, 16(R19)
	MOVD	8(RSP), R19
	MOVD	0(RSP), R30
	RET

GLOBL runtime·cosmo_darwin_dlsym_trampoline_addr(SB), RODATA, $8
DATA runtime·cosmo_darwin_dlsym_trampoline_addr(SB)/8, $runtime·cosmo_darwin_dlsym_trampoline<ABI0>(SB)

TEXT runtime·cosmo_darwin_sysctlbyname_trampoline<ABI0>(SB),NOSPLIT,$48
	MOVD	R30, 0(RSP)
	MOVD	R19, 8(RSP)
	MOVD	R0, R19
	MOVD	0(R19), R0
	MOVD	8(R19), R1
	MOVD	16(R19), R2
	MOVD	24(R19), R3
	MOVD	32(R19), R4
	MOVD	runtime·cosmoDarwinSysctlbynameFn(SB), R11
	BL	(R11)
	MOVD	R0, 40(R19)
	MOVD	8(RSP), R19
	MOVD	0(RSP), R30
	RET

GLOBL runtime·cosmo_darwin_sysctlbyname_trampoline_addr(SB), RODATA, $8
DATA runtime·cosmo_darwin_sysctlbyname_trampoline_addr(SB)/8, $runtime·cosmo_darwin_sysctlbyname_trampoline<ABI0>(SB)

TEXT runtime·cosmo_darwin_pthread_key_create_trampoline<ABI0>(SB),NOSPLIT,$48
	MOVD	R30, 0(RSP)
	MOVD	R19, 8(RSP)
	MOVD	R0, R19
	MOVD	0(R19), R0
	MOVD	8(R19), R1
	MOVD	runtime·cosmoDarwinTLSKeyCreateFn(SB), R11
	BL	(R11)
	MOVD	8(RSP), R19
	MOVD	0(RSP), R30
	RET

GLOBL runtime·cosmo_darwin_pthread_key_create_trampoline_addr(SB), RODATA, $8
DATA runtime·cosmo_darwin_pthread_key_create_trampoline_addr(SB)/8, $runtime·cosmo_darwin_pthread_key_create_trampoline<ABI0>(SB)

TEXT runtime·cosmo_darwin_pthread_setspecific_trampoline<ABI0>(SB),NOSPLIT,$48
	MOVD	R30, 0(RSP)
	MOVD	R19, 8(RSP)
	MOVD	R0, R19
	MOVD	0(R19), R0
	MOVD	8(R19), R1
	MOVD	runtime·cosmoDarwinTLSSetspecificFn(SB), R11
	BL	(R11)
	MOVD	8(RSP), R19
	MOVD	0(RSP), R30
	RET

GLOBL runtime·cosmo_darwin_pthread_setspecific_trampoline_addr(SB), RODATA, $8
DATA runtime·cosmo_darwin_pthread_setspecific_trampoline_addr(SB)/8, $runtime·cosmo_darwin_pthread_setspecific_trampoline<ABI0>(SB)

// ARM64 doesn't use settls - TLS is set differently
TEXT runtime·settls(SB),NOSPLIT,$0
	RET

// Darwin pthread_create wrapper for newosproc.
// func pthread_create_trampoline(mp unsafe.Pointer) int32
// Calls Syslib.pthread_create with darwinThreadEntry as the thread function.
TEXT runtime·pthread_create_trampoline(SB),NOSPLIT|NOFRAME,$0-12
	// Save LR (NOFRAME + BL clobbers it)
	MOVD	R30, R19
	// In NOFRAME functions, mp+0(FP) is addressed relative to entry SP.
	// Load it before reserving local stack space.
	MOVD	mp+0(FP), R3		// arg = mp (passed to thread function)
	// Call Syslib.pthread_create(&thread, NULL, darwinThreadEntry, mp)
	SUB	$16, RSP
	MOVD	RSP, R0			// &thread
	MOVD	$0, R1			// attr = NULL
	MOVD	$runtime·darwinThreadEntry(SB), R2	// start_routine
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_PTHREAD_CREATE(R12), R11
	BL	(R11)
	ADD	$16, RSP
	MOVD	R19, R30		// restore LR
	MOVW	R0, ret+8(FP)
	RET

// Darwin thread entry point. Called by pthread_create with M* as argument.
// Mirror runtime·mstart_stub on darwin/arm64: the new thread is already on
// its pthread stack, so we only need to bind g0 and transfer control to mstart.
// Note: called with the platform C calling convention.
TEXT runtime·darwinThreadEntry(SB),NOSPLIT,$160
	// Save callee-save registers.
	SAVE_R19_TO_R28(8)
	SAVE_F8_TO_F15(88)

	// R0 points to the m.
	MOVD	m_g0(R0), g
	BL	·save_g(SB)

	BL	runtime·mstart(SB)

	// Restore callee-save registers.
	RESTORE_R19_TO_R28(8)
	RESTORE_F8_TO_F15(88)

	// Go is done with this OS thread.
	MOVD	$0, R0
	RET

// readTLSBase reads TPIDRRO_EL0 (Darwin TLS base register).
TEXT runtime·readTLSBase(SB),NOSPLIT|NOFRAME,$0-8
	MRS	TPIDRRO_EL0, R0
	BIC	$7, R0		// clear low bits (tag)
	MOVD	R0, ret+0(FP)
	RET

// readTLSGDarwinOffset returns the TLS offset for g (tls_g_darwin).
TEXT runtime·readTLSGDarwinOffset(SB),NOSPLIT|NOFRAME,$0-8
	MOVD	runtime·tls_g_darwin(SB), R0
	MOVD	R0, ret+0(FP)
	RET

TEXT runtime·ulock_wait(SB),NOSPLIT|NOFRAME,$0-20
	MOVW	flags+0(FP), R0
	MOVD	addr+8(FP), R1
	MOVW	val+16(FP), R2	// expected value at *addr
	MOVD	$0, R3		// timeout = 0 (wait forever)
	MOVD	$0x100001F, R16	// __ulock_wait trap number
	WORD	$0xd4001001	// SVC #0x80
	RET

TEXT runtime·ulock_wake(SB),NOSPLIT|NOFRAME,$0-12
	MOVW	flags+0(FP), R0
	MOVD	addr+8(FP), R1
	MOVD	$0, R2
	MOVD	$0x1000020, R16	// __ulock_wake trap number
	WORD	$0xd4001001	// SVC #0x80
	RET

TEXT runtime·dispatch_semaphore_create(SB),NOSPLIT|NOFRAME,$0-16
	MOVD	R30, R19
	MOVD	value+0(FP), R0
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_DISPATCH_SEMAPHORE_CREATE(R12), R11
	BL	(R11)
	MOVD	R19, R30
	MOVD	R0, ret+8(FP)
	RET

TEXT runtime·dispatch_semaphore_signal(SB),NOSPLIT|NOFRAME,$0-16
	MOVD	R30, R19
	MOVD	sema+0(FP), R0
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_DISPATCH_SEMAPHORE_SIGNAL(R12), R11
	BL	(R11)
	MOVD	R19, R30
	MOVW	R0, ret+8(FP)
	RET

TEXT runtime·dispatch_semaphore_wait(SB),NOSPLIT|NOFRAME,$0-20
	MOVD	R30, R19
	MOVD	sema+0(FP), R0
	MOVD	timeout+8(FP), R1
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_DISPATCH_SEMAPHORE_WAIT(R12), R11
	BL	(R11)
	MOVD	R19, R30
	MOVW	R0, ret+16(FP)
	RET

TEXT runtime·dispatch_release(SB),NOSPLIT|NOFRAME,$0-8
	MOVD	R30, R19
	MOVD	sema+0(FP), R0
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_DISPATCH_RELEASE(R12), R11
	BL	(R11)
	MOVD	R19, R30
	RET

TEXT runtime·dispatch_walltime(SB),NOSPLIT|NOFRAME,$0-16
	MOVD	R30, R19
	MOVD	$0, R0
	MOVD	delta+0(FP), R1
	MOVD	runtime·libc___syslib(SB), R12
	MOVD	SYSLIB_DISPATCH_WALLTIME(R12), R11
	BL	(R11)
	MOVD	R19, R30
	MOVD	R0, ret+8(FP)
	RET

// kqueue/kevent Darwin syscall wrappers.
#define SYS_DARWIN_KQUEUE 362
#define SYS_DARWIN_KEVENT 363

// func kqueue() int32
// Returns kqueue fd on success, negative errno on failure.
TEXT runtime·kqueue(SB),NOSPLIT,$0-4
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	kqueue_linux
	MOVD	$SYS_DARWIN_KQUEUE, R16
	WORD	$0xd4001001
	BCS	kqueue_err
	MOVW	R0, ret+0(FP)
	RET
kqueue_err:
	NEG	R0, R0
	MOVW	R0, ret+0(FP)
	RET
kqueue_linux:
	// Linux: epoll is used instead. Should not be called.
	MOVD	$-38, R0	// ENOSYS
	MOVW	R0, ret+0(FP)
	RET

// func kevent(kq int32, ch *keventt, nch int32, ev *keventt, nev int32, ts *timespec) int32
// Returns number of events on success, negative errno on failure.
TEXT runtime·kevent(SB),NOSPLIT,$0-52
	MOVW	runtime·libc___hostos(SB), R10
	ANDS	$_HOSTXNU, R10, ZR
	BEQ	kevent_linux
	MOVW	kq+0(FP), R0
	MOVD	ch+8(FP), R1
	MOVW	nch+16(FP), R2
	MOVD	ev+24(FP), R3
	MOVW	nev+32(FP), R4
	MOVD	ts+40(FP), R5
	MOVD	$SYS_DARWIN_KEVENT, R16
	WORD	$0xd4001001
	BCS	kevent_err
	MOVW	R0, ret+48(FP)
	RET
kevent_err:
	NEG	R0, R0
	MOVW	R0, ret+48(FP)
	RET
kevent_linux:
	MOVD	$-38, R0	// ENOSYS
	MOVW	R0, ret+48(FP)
	RET

// callCgoMmap/callCgoMunmap are only called when cgo is enabled.
// With CGO_ENABLED=0, _cgo_mmap is nil and these are never reached.
TEXT runtime·callCgoMmap(SB),NOSPLIT,$0
	BRK
	RET

TEXT runtime·callCgoMunmap(SB),NOSPLIT,$0
	BRK
	RET

// func cosmoHostThreadStart() uintptr
TEXT runtime·cosmoHostThreadStart(SB),NOSPLIT|NOFRAME,$0-8
	MOVD	$0, R0
	MOVD	R0, ret+0(FP)
	RET
