// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

//
// System calls and other sys.stuff for AMD64, Cosmopolitan
// Cosmopolitan uses Linux syscall numbers and conventions.
//

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_amd64.h"

#define AT_FDCWD -100

#define SYS_read		0
#define SYS_write		1
#define SYS_close		3
#define SYS_mmap		9
#define SYS_munmap		11
#define SYS_brk 		12
#define SYS_rt_sigaction	13
#define SYS_rt_sigprocmask	14
#define SYS_rt_sigreturn	15
#define SYS_sched_yield 	24
#define SYS_mincore		27
#define SYS_madvise		28
#define SYS_nanosleep		35
#define SYS_setittimer		38
#define SYS_getpid		39
#define SYS_socket		41
#define SYS_connect		42
#define SYS_clone		56
#define SYS_exit		60
#define SYS_kill		62
#define SYS_sigaltstack 	131
#define SYS_arch_prctl		158
#define SYS_gettid		186
#define SYS_futex		202
#define SYS_sched_getaffinity	204
#define SYS_timer_create	222
#define SYS_timer_settime	223
#define SYS_timer_delete	226
#define SYS_clock_gettime	228
#define SYS_exit_group		231
#define SYS_tgkill		234
#define SYS_openat		257
#define SYS_faccessat		269
#define SYS_pipe2		293

// Darwin x86_64 syscall numbers (BSD-style).
// Convention: number in AX, args in DI,SI,DX,R10,R8,R9.
// Carry flag set on error with errno in AX.
#define SYS_darwin_kqueue		0x2000000+362
#define SYS_darwin_kevent		0x2000000+363
#define SYS_darwin_pipe			0x2000000+42
#define SYS_darwin_sigaction		0x2000000+46
#define SYS_darwin_sigprocmask		0x2000000+48
#define SYS_darwin_sigaltstack		0x2000000+53
#define SYS_darwin_setitimer		0x2000000+83
#define SYS_darwin_getpid		0x2000000+20
#define SYS_darwin_gettid		0x2000000+372
#define SYS_darwin_kill			0x2000000+37
#define SYS_darwin_read			0x2000000+3
#define SYS_darwin_write		0x2000000+4
#define SYS_darwin_close		0x2000000+6
#define SYS_darwin_mmap			0x2000000+197
#define SYS_darwin_munmap		0x2000000+73
#define SYS_darwin_mincore		0x2000000+78
#define SYS_darwin_madvise		0x2000000+75
#define SYS_darwin_fcntl		0x2000000+92
#define SYS_darwin_mprotect		0x2000000+74
#define SYS_darwin_exit			0x2000000+1
#define SYS_darwin_brk			0x2000000+45

// Host OS values (from libc/dce.h)
// Host OS bit flags — must match runtime/cosmo_hostos.go and cosmo.HOSTXNU.
#define _HOSTXNU		8
#define CLOCK_MONOTONIC_DARWIN	6

// Offsets within the Darwin loader Syslib table.
// See ape/loader_syslib.h struct Syslib for the canonical field layout.
// Each function pointer is 8 bytes on amd64.
#define SYSLIB_PTHREAD_CREATE	72
#define SYSLIB_PTHREAD_SIGMASK	96
#define SYSLIB_DISPATCH_SEMAPHORE_CREATE 112
#define SYSLIB_DISPATCH_SEMAPHORE_SIGNAL 120
#define SYSLIB_DISPATCH_SEMAPHORE_WAIT 128
#define SYSLIB_DISPATCH_WALLTIME 136
#define SYSLIB_DISPATCH_RELEASE 152
#define SYSLIB_SIGACTION	272
#define _HOSTWINDOWS		4

TEXT runtime·exit(SB),NOSPLIT,$0-4
	MOVL	runtime·libc___hostos(SB), CX
	TESTL	$4, CX
	JNZ	exit_windows
	CMPL	CX, $_HOSTXNU
	JEQ	exit_darwin
	MOVL	code+0(FP), DI
	MOVL	$SYS_exit_group, AX
	SYSCALL
	RET
exit_windows:
	MOVL	code+0(FP), CX
	MOVQ	SP, BX
	ANDQ	$~15, SP
	SUBQ	$32, SP
	MOVQ	runtime·_ExitProcess(SB), AX
	CALL	AX
	INT	$3
exit_darwin:
	MOVL	code+0(FP), DI
	MOVL	$SYS_darwin_exit, AX
	SYSCALL
	RET

// func exitThread(wait *atomic.Uint32)
TEXT runtime·exitThread(SB),NOSPLIT,$0-8
	MOVQ	wait+0(FP), AX
	// We're done using the stack.
	MOVL	$0, (AX)
	MOVL	runtime·libc___hostos(SB), CX
	TESTL	$4, CX
	JNZ	exitThread_windows
	CMPL	CX, $_HOSTXNU
	JEQ	exitThread_darwin
	MOVL	$0, DI	// exit code
	MOVL	$SYS_exit, AX
	SYSCALL
	// We may not even have a stack any more.
	INT	$3
	JMP	0(PC)
exitThread_windows:
	MOVQ	SP, BX
	ANDQ	$~15, SP
	SUBQ	$32, SP
	XORL	CX, CX
	MOVQ	runtime·_ExitThread(SB), AX
	CALL	AX
	INT	$3
exitThread_darwin:
	MOVL	$0, DI	// exit code
	MOVL	$SYS_darwin_exit, AX
	SYSCALL
	INT	$3
	JMP	0(PC)

TEXT runtime·open(SB),NOSPLIT,$0-20
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JNE	open_linux
	// macOS: use openat with Darwin syscall number (463).
	MOVL	$AT_FDCWD, DI
	MOVQ	name+0(FP), SI
	MOVL	mode+8(FP), DX
	MOVL	perm+12(FP), R10
	MOVL	$(0x2000000+463), AX
	SYSCALL
	JCS	open_err
	JMP	open_done
open_linux:
	MOVL	$AT_FDCWD, DI
	MOVQ	name+0(FP), SI
	MOVL	mode+8(FP), DX
	MOVL	perm+12(FP), R10
	MOVL	$SYS_openat, AX
	SYSCALL
open_done:
	CMPQ	AX, $0xfffffffffffff001
	JLS	2(PC)
	MOVL	$-1, AX
	MOVL	AX, ret+16(FP)
	RET
open_err:
	NEGQ	AX
	MOVL	AX, ret+16(FP)
	RET

TEXT runtime·closefd(SB),NOSPLIT,$0-12
	MOVL	fd+0(FP), DI
	MOVL	runtime·libc___hostos(SB), CX
	TESTL	$_HOSTWINDOWS, CX
	JNZ	closefd_windows
	CMPL	CX, $_HOSTXNU
	JEQ	closefd_darwin
	MOVL	$SYS_close, AX
	SYSCALL
	JMP	closefd_done
closefd_windows:
	CMPL	DI, $0
	JLT	closefd_windows_handle
	CMPL	DI, $2
	JLE	closefd_windows_ok
closefd_windows_handle:
	MOVQ	SP, BX
	ANDQ	$~15, SP
	SUBQ	$32, SP
	MOVL	DI, CX
	MOVQ	runtime·_CloseHandle(SB), AX
	CALL	AX
	MOVQ	BX, SP
	TESTQ	AX, AX
	JZ	closefd_err
closefd_windows_ok:
	MOVL	$0, AX
	MOVL	AX, ret+8(FP)
	RET
closefd_darwin:
	MOVL	$SYS_darwin_close, AX
	SYSCALL
	JCS	closefd_err
	MOVL	$0, AX
	MOVL	AX, ret+8(FP)
	RET
closefd_err:
	MOVL	$-1, AX
	MOVL	AX, ret+8(FP)
	RET
closefd_done:
	CMPQ	AX, $0xfffffffffffff001
	JLS	2(PC)
	MOVL	$-1, AX
	MOVL	AX, ret+8(FP)
	RET

TEXT runtime·write1(SB),NOSPLIT,$0-28
	MOVQ	fd+0(FP), DI
	MOVQ	p+8(FP), SI
	MOVL	n+16(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	TESTL	$_HOSTWINDOWS, CX
	JNZ	write1_windows
	CMPL	CX, $_HOSTXNU
	JEQ	write1_darwin
	MOVL	$SYS_write, AX
	SYSCALL
	JMP	write1_done
write1_windows:
	MOVQ	SP, BX
	ANDQ	$~15, SP
	SUBQ	$64, SP
	MOVQ	SI, 48(SP)
	MOVL	DX, 56(SP)
	CMPQ	DI, $1
	JEQ	write1_windows_stdout
	CMPQ	DI, $2
	JEQ	write1_windows_stderr
	MOVQ	DI, AX
	JMP	write1_windows_write
write1_windows_stdout:
	MOVQ	$-11, CX	// STD_OUTPUT_HANDLE
	MOVQ	runtime·_GetStdHandle(SB), AX
	CALL	AX
	JMP	write1_windows_write
write1_windows_stderr:
	MOVQ	$-12, CX	// STD_ERROR_HANDLE
	MOVQ	runtime·_GetStdHandle(SB), AX
	CALL	AX
write1_windows_write:
	MOVQ	AX, CX
	MOVQ	48(SP), DX
	MOVL	56(SP), R8
	LEAQ	40(SP), R9
	MOVQ	$0, 32(SP)	// lpOverlapped
	MOVL	$0, 40(SP)	// bytes written
	MOVQ	runtime·_WriteFile(SB), AX
	CALL	AX
	TESTQ	AX, AX
	JZ	write1_windows_err
	MOVL	40(SP), AX
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET
write1_windows_err:
	MOVQ	BX, SP
	MOVL	$-1, AX
	MOVL	AX, ret+24(FP)
	RET
write1_darwin:
	MOVL	$SYS_darwin_write, AX
	SYSCALL
	JCS	write1_err
write1_done:
	MOVL	AX, ret+24(FP)
	RET
write1_err:
	NEGQ	AX
	MOVL	AX, ret+24(FP)
	RET

TEXT runtime·read(SB),NOSPLIT,$0-28
	MOVL	fd+0(FP), DI
	MOVQ	p+8(FP), SI
	MOVL	n+16(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	read_darwin
	MOVL	$SYS_read, AX
	SYSCALL
	JMP	read_done
read_darwin:
	MOVL	$SYS_darwin_read, AX
	SYSCALL
	JCS	read_err
read_done:
	MOVL	AX, ret+24(FP)
	RET
read_err:
	NEGQ	AX
	MOVL	AX, ret+24(FP)
	RET

// func pipe2(flags int32) (r, w int32, errno int32)
TEXT runtime·pipe2(SB),NOSPLIT,$0-20
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	pipe2_darwin
	LEAQ	r+8(FP), DI
	MOVL	flags+0(FP), SI
	MOVL	$SYS_pipe2, AX
	SYSCALL
	MOVL	AX, errno+16(FP)
	RET
pipe2_darwin:
	MOVL	$(0x2000000+42), AX
	SYSCALL
	JCS	pipe2_darwin_err
	MOVL	AX, r+8(FP)
	MOVL	DX, w+12(FP)
	MOVL	flags+0(FP), CX
	TESTL	$0x80000, CX
	JZ	pipe2_darwin_ok
	MOVL	r+8(FP), DI
	MOVL	$2, SI
	MOVL	$1, DX
	MOVL	$(0x2000000+92), AX
	SYSCALL
	MOVL	w+12(FP), DI
	MOVL	$2, SI
	MOVL	$1, DX
	MOVL	$(0x2000000+92), AX
	SYSCALL
pipe2_darwin_ok:
	MOVL	$0, AX
	MOVL	AX, errno+16(FP)
	RET
pipe2_darwin_err:
	NEGQ	AX
	MOVL	AX, errno+16(FP)
	RET

TEXT runtime·usleep(SB),NOSPLIT,$56-4
	MOVL	$0, DX
	MOVL	usec+0(FP), AX
	MOVL	$1000000, CX
	DIVL	CX
	MOVQ	AX, 0(SP)
	MOVL	$1000, AX	// usec to nsec
	MULL	DX
	MOVQ	AX, 8(SP)

	MOVL	runtime·libc___hostos(SB), CX
	TESTL	$_HOSTWINDOWS, CX
	JNZ	usleep_windows
	CMPL	CX, $_HOSTXNU
	JEQ	usleep_darwin

	// nanosleep(&ts, 0)
	MOVQ	SP, DI
	MOVL	$0, SI
	MOVL	$SYS_nanosleep, AX
	SYSCALL
	RET

usleep_darwin:
	MOVQ	runtime·libc___syslib(SB), R8
	MOVQ	32(R8), R8
	MOVQ	R8, 16(SP)
	MOVQ	SP, 24(SP)
	MOVQ	$0, 32(SP)
	LEAQ	48(SP), R8
	MOVQ	R8, 40(SP)
	LEAQ	16(SP), DI
	CALL	runtime·syslib_call2_trampoline(SB)
	RET
usleep_windows:
	MOVQ	SP, BX
	ANDQ	$~15, SP
	SUBQ	$64, SP
	MOVL	usec+0(FP), AX
	ADDL	$999, AX
	MOVL	$1000, CX
	XORL	DX, DX
	DIVL	CX
	MOVL	AX, 32(SP)
	MOVL	runtime·sigsendWake(SB), AX
	MOVL	AX, 36(SP)
usleep_windows_loop:
	MOVL	32(SP), AX
	TESTL	AX, AX
	JZ	usleep_windows_done
	MOVL	AX, CX
	CMPL	CX, $10
	JBE	usleep_windows_chunk
	MOVL	$10, CX
usleep_windows_chunk:
	SUBL	CX, AX
	MOVL	AX, 32(SP)
	MOVQ	runtime·_Sleep(SB), AX
	CALL	AX
	MOVL	runtime·sigsendWake(SB), AX
	CMPL	AX, 36(SP)
	JNE	usleep_windows_done
	JMP	usleep_windows_loop
usleep_windows_done:
	MOVQ	BX, SP
	RET

TEXT runtime·gettid(SB),NOSPLIT,$0-4
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	gettid_darwin
	MOVL	$SYS_gettid, AX
	SYSCALL
	JMP	gettid_done
gettid_darwin:
	MOVL	$SYS_darwin_gettid, AX
	SYSCALL
	JCC	gettid_done
	XORL	AX, AX
gettid_done:
	MOVL	AX, ret+0(FP)
	RET

TEXT runtime·raise(SB),NOSPLIT,$0
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	raise_darwin
	MOVL	$SYS_getpid, AX
	SYSCALL
	MOVL	AX, R12
	MOVL	$SYS_gettid, AX
	SYSCALL
	MOVL	AX, SI	// arg 2 tid
	MOVL	R12, DI	// arg 1 pid
	MOVL	sig+0(FP), DX	// arg 3
	MOVL	$SYS_tgkill, AX
	SYSCALL
	RET
raise_darwin:
	MOVL	sig+0(FP), SI
	MOVL	$SYS_darwin_getpid, AX
	SYSCALL
	MOVL	AX, DI
	MOVL	$SYS_darwin_kill, AX
	SYSCALL
	RET

TEXT runtime·raiseproc(SB),NOSPLIT,$0
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	raiseproc_darwin
	MOVL	$SYS_getpid, AX
	SYSCALL
	MOVL	AX, DI	// arg 1 pid
	MOVL	sig+0(FP), SI	// arg 2
	MOVL	$SYS_kill, AX
	SYSCALL
	RET
raiseproc_darwin:
	MOVL	sig+0(FP), SI
	MOVL	$SYS_darwin_getpid, AX
	SYSCALL
	MOVL	AX, DI
	MOVL	$SYS_darwin_kill, AX
	SYSCALL
	RET

TEXT ·getpid(SB),NOSPLIT,$0-8
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	getpid_darwin
	MOVL	$SYS_getpid, AX
	SYSCALL
	MOVQ	AX, ret+0(FP)
	RET
getpid_darwin:
	MOVL	$SYS_darwin_getpid, AX
	SYSCALL
	MOVQ	AX, ret+0(FP)
	RET

TEXT ·tgkill(SB),NOSPLIT,$0
	MOVQ	tgid+0(FP), DI
	MOVQ	tid+8(FP), SI
	MOVQ	sig+16(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	tgkill_darwin
	MOVL	$SYS_tgkill, AX
	SYSCALL
	RET
tgkill_darwin:
	MOVQ	SI, DI
	MOVQ	DX, SI
	MOVL	$(0x2000000+328), AX
	SYSCALL
	RET

TEXT runtime·setitimer(SB),NOSPLIT,$0-24
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	setitimer_darwin
	MOVL	mode+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVL	$SYS_setittimer, AX
	SYSCALL
	RET
setitimer_darwin:
	MOVL	mode+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVL	$SYS_darwin_setitimer, AX
	SYSCALL
	RET

TEXT runtime·mincore(SB),NOSPLIT,$0-28
	MOVQ	addr+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVQ	dst+16(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	mincore_darwin
	MOVL	$SYS_mincore, AX
	SYSCALL
	JMP	mincore_done
mincore_darwin:
	MOVL	$SYS_darwin_mincore, AX
	SYSCALL
mincore_done:
	MOVL	AX, ret+24(FP)
	RET

// func nanotime1() int64
TEXT runtime·nanotime1(SB),NOSPLIT,$16-8
	MOVQ	SP, R12	// Save old SP; R12 unchanged by C code.

	MOVQ	g_m(R14), BX // BX unchanged by C code.

	// Set vdsoPC and vdsoSP for SIGPROF traceback.
	MOVQ	m_vdsoPC(BX), CX
	MOVQ	m_vdsoSP(BX), DX
	MOVQ	CX, 0(SP)
	MOVQ	DX, 8(SP)

	LEAQ	ret+0(FP), DX
	MOVQ	-8(DX), CX
	MOVQ	CX, m_vdsoPC(BX)
	MOVQ	DX, m_vdsoSP(BX)

	CMPQ	R14, m_curg(BX)	// Only switch if on curg.
	JNE	noswitch

	MOVQ	m_g0(BX), DX
	MOVQ	(g_sched+gobuf_sp)(DX), SP	// Set SP to g0 stack

noswitch:
	SUBQ	$16, SP		// Space for results
	ANDQ	$~15, SP	// Align for C code

	MOVL	runtime·libc___hostos(SB), CX
	TESTL	$_HOSTWINDOWS, CX
	JNZ	windows_nanotime
	CMPL	CX, $_HOSTXNU
	JNE	linux_nanotime

	// macOS: clock_gettime via loader Syslib with Darwin clock id.
	MOVL	$CLOCK_MONOTONIC_DARWIN, DI
	MOVQ	SP, SI
	MOVQ	runtime·libc___syslib(SB), AX
	MOVQ	24(AX), AX
	CALL	AX
	JMP	nanotime_done

linux_nanotime:
	// Use syscall directly - Cosmopolitan supports clock_gettime
	MOVL	$1, DI // CLOCK_MONOTONIC
	LEAQ	0(SP), SI
	MOVQ	$SYS_clock_gettime, AX
	SYSCALL
nanotime_done:
	MOVQ	0(SP), AX	// sec
	MOVQ	8(SP), DX	// nsec (timespec) or usec (timeval)
	MOVQ	R12, SP		// Restore real SP
	// Restore vdsoPC, vdsoSP
	MOVQ	8(SP), CX
	MOVQ	CX, m_vdsoSP(BX)
	MOVQ	0(SP), CX
	MOVQ	CX, m_vdsoPC(BX)
	// Convert sec*1e9 + nsec to nanoseconds.
	IMULQ	$1000000000, AX
	ADDQ	DX, AX
	MOVQ	AX, ret+0(FP)
	RET
windows_nanotime:
	SUBQ	$48, SP
	LEAQ	32(SP), CX
	MOVQ	runtime·_QueryPerformanceCounter(SB), AX
	CALL	AX
	LEAQ	40(SP), CX
	MOVQ	runtime·_QueryPerformanceFrequency(SB), AX
	CALL	AX
	MOVQ	32(SP), AX
	MOVQ	40(SP), R8
	XORL	DX, DX
	DIVQ	R8
	IMULQ	$1000000000, AX
	MOVQ	AX, R9
	MOVQ	DX, AX
	IMULQ	$1000000000, AX
	XORL	DX, DX
	DIVQ	R8
	ADDQ	R9, AX
	MOVQ	R12, SP		// Restore real SP
	// Restore vdsoPC, vdsoSP
	MOVQ	8(SP), CX
	MOVQ	CX, m_vdsoSP(BX)
	MOVQ	0(SP), CX
	MOVQ	CX, m_vdsoPC(BX)
	MOVQ	AX, ret+0(FP)
	RET

// func rtsigprocmask(how int32, new, old *sigset_t, size int32)
TEXT runtime·rtsigprocmask(SB),NOSPLIT,$0-28
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	rtsigprocmask_darwin
	// Linux: use rt_sigprocmask syscall directly.
	MOVL	how+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVL	size+24(FP), R10
	MOVL	$SYS_rt_sigprocmask, AX
	SYSCALL
	CMPQ	AX, $0xfffffffffffff001
	JLS	2(PC)
	MOVL	$0xf1, 0xf1  // crash
	RET
rtsigprocmask_darwin:
	// macOS: use pthread_sigmask via Syslib[96].
	// Cosmopolitan how values (0/1/2) map to Darwin (1/2/3).
	// On amd64, both Cosmopolitan and Darwin sigset_t are 8 bytes,
	// so no sigset_t layout translation is needed (unlike arm64).
	MOVQ	new+8(FP), R9
	MOVQ	old+16(FP), R8
	MOVL	how+0(FP), CX
	ADDL	$1, CX		// cosmo 0/1/2 -> darwin 1/2/3
	MOVQ	CX, DI		// how (translated)
	TESTQ	R9, R9
	JZ	rtsigprocmask_no_new
	MOVQ	R9, SI		// set = new
	JMP	rtsigprocmask_have_new
rtsigprocmask_no_new:
	XORL	SI, SI		// set = NULL
rtsigprocmask_have_new:
	TESTQ	R8, R8
	JZ	rtsigprocmask_no_old
	MOVQ	R8, DX		// oset = old
	JMP	rtsigprocmask_call
rtsigprocmask_no_old:
	XORL	DX, DX		// oset = NULL
rtsigprocmask_call:
	MOVQ	runtime·libc___syslib(SB), R10
	MOVQ	SYSLIB_PTHREAD_SIGMASK(R10), R10
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	R10
	MOVQ	BX, SP
	TESTL	AX, AX
	JZ	2(PC)
	MOVL	$0xf1, 0xf1  // crash on pthread_sigmask failure
	RET

// func rt_sigaction(sig int, new, old *sigactiont, size int) int32
TEXT runtime·rt_sigaction(SB),NOSPLIT,$0-36
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	rt_sigaction_darwin
	// Linux: use rt_sigaction syscall.
	MOVQ	sig+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVQ	size+24(FP), R10
	MOVL	$SYS_rt_sigaction, AX
	SYSCALL
	MOVL	AX, ret+32(FP)
	RET
rt_sigaction_darwin:
	// macOS: use sigaction via BSD syscall (46 | 0x2000000).
	// Darwin sigaction takes 3 args (no size), matching arm64 logic.
	MOVQ	sig+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVL	$SYS_darwin_sigaction, AX
	SYSCALL
	MOVL	AX, ret+32(FP)
	RET

TEXT runtime·sigfwd(SB),NOSPLIT,$0-32
	MOVQ	fn+0(FP),    AX
	MOVL	sig+8(FP),   DI
	MOVQ	info+16(FP), SI
	MOVQ	ctx+24(FP),  DX
	MOVQ	SP, BX		// callee-saved
	ANDQ	$~15, SP     // alignment for x86_64 ABI
	CALL	AX
	MOVQ	BX, SP
	RET

// Called using C ABI.
TEXT runtime·sigtramp(SB),NOSPLIT|TOPFRAME|NOFRAME,$0
	// Transition from C ABI to Go ABI.
	PUSH_REGS_HOST_TO_ABI0()

	// Set up ABIInternal environment: g in R14, cleared X15.
	CALL	runtime·load_g(SB)
	PXOR	X15, X15

	// Reserve space for spill slots.
	NOP	SP		// disable vet stack checking
	ADJSP   $24

	// Call into the Go signal handler
	MOVQ	DI, AX	// sig
	MOVQ	SI, BX	// info
	MOVQ	DX, CX	// ctx
	CALL	·sigtrampgo<ABIInternal>(SB)

	ADJSP	$-24

	POP_REGS_HOST_TO_ABI0()
	RET

// Used instead of sigtramp in programs that use cgo.
TEXT runtime·cgoSigtramp(SB),NOSPLIT,$0
	JMP	runtime·sigtramp(SB)

TEXT runtime·sigreturn__sigaction(SB),NOSPLIT,$0
	MOVQ	$SYS_rt_sigreturn, AX
	SYSCALL
	INT $3	// not reached

// func mmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (p unsafe.Pointer, err int)
TEXT runtime·sysMmap(SB),NOSPLIT,$0
	MOVQ	addr+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVL	prot+16(FP), DX
	MOVL	flags+20(FP), R10
	MOVL	fd+24(FP), R8
	MOVL	off+28(FP), R9

	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	mmap_darwin
	MOVL	$SYS_mmap, AX
	SYSCALL
	JMP	mmap_check
mmap_darwin:
	MOVL	$SYS_darwin_mmap, AX
	SYSCALL
	JCS	mmap_err
	MOVQ	AX, p+32(FP)
	MOVQ	$0, err+40(FP)
	RET
mmap_err:
	NEGQ	AX
	MOVQ	$0, p+32(FP)
	MOVQ	AX, err+40(FP)
	RET
mmap_check:
	CMPQ	AX, $0xfffffffffffff001
	JLS	mmap_ok
	NOTQ	AX
	INCQ	AX
	MOVQ	$0, p+32(FP)
	MOVQ	AX, err+40(FP)
	RET
mmap_ok:
	MOVQ	AX, p+32(FP)
	MOVQ	$0, err+40(FP)
	RET

// func munmap(addr unsafe.Pointer, n uintptr)
TEXT runtime·sysMunmap(SB),NOSPLIT,$0
	MOVQ	addr+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	munmap_darwin
	MOVQ	$SYS_munmap, AX
	SYSCALL
	JMP	munmap_check
munmap_darwin:
	MOVQ	$SYS_darwin_munmap, AX
	SYSCALL
	JCS	munmap_crash
	RET
munmap_check:
	CMPQ	AX, $0xfffffffffffff001
	JLS	2(PC)
munmap_crash:
	MOVL	$0xf1, 0xf1  // crash
	RET

// func walltime() (sec int64, nsec int32)
TEXT runtime·walltime(SB),NOSPLIT,$16-12
	MOVL	runtime·libc___hostos(SB), CX
	TESTL	$_HOSTWINDOWS, CX
	JNZ	walltime_windows
	CMPL	CX, $_HOSTXNU
	JNE	walltime_linux
	// macOS: clock_gettime via loader Syslib.
	MOVL	$0, DI
	MOVQ	SP, SI
	MOVQ	runtime·libc___syslib(SB), AX
	MOVQ	24(AX), AX
	CALL	AX
	MOVQ	0(SP), AX	// sec
	MOVQ	8(SP), DX	// nsec
	JMP	walltime_done
walltime_linux:
	MOVL	$0, DI // CLOCK_REALTIME
	LEAQ	0(SP), SI
	MOVQ	$SYS_clock_gettime, AX
	SYSCALL
	MOVQ	0(SP), AX	// sec
	MOVQ	8(SP), DX	// nsec
walltime_done:
	MOVQ	AX, sec+0(FP)
	MOVL	DX, nsec+8(FP)
	RET
walltime_windows:
	MOVQ	SP, BX
	ANDQ	$~15, SP
	SUBQ	$48, SP
	LEAQ	40(SP), CX
	MOVQ	runtime·_GetSystemTimeAsFileTime(SB), AX
	CALL	AX
	MOVL	40(SP), AX
	MOVL	44(SP), DX
	SHLQ	$32, DX
	ORQ	DX, AX
	MOVQ	$116444736000000000, CX
	SUBQ	CX, AX
	MOVQ	$10000000, CX
	XORL	DX, DX
	DIVQ	CX
	IMULQ	$100, DX
	MOVQ	BX, SP
	JMP	walltime_done

TEXT runtime·madvise(SB),NOSPLIT,$0
	MOVQ	addr+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVL	flags+16(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JNE	madvise_linux
	// macOS: madvise syscall (75).
	MOVL	$SYS_darwin_madvise, AX
	SYSCALL
	JMP	madvise_done
madvise_linux:
	MOVQ	$SYS_madvise, AX
	SYSCALL
madvise_done:
	MOVL	AX, ret+24(FP)
	RET

// int64 futex(int32 *uaddr, int32 op, int32 val,
//	struct timespec *timeout, int32 *uaddr2, int32 val2);
TEXT runtime·futex(SB),NOSPLIT,$0
	MOVQ	addr+0(FP), DI
	MOVL	op+8(FP), SI
	MOVL	val+12(FP), DX
	MOVQ	ts+16(FP), R10
	MOVQ	addr2+24(FP), R8
	MOVL	val3+32(FP), R9
	MOVL	$SYS_futex, AX
	SYSCALL
	MOVL	AX, ret+40(FP)
	RET

// int32 clone(int32 flags, void *stk, M *mp, G *gp, void (*fn)(void));
TEXT runtime·clone(SB),NOSPLIT|NOFRAME,$0
	MOVL	flags+0(FP), DI
	MOVQ	stk+8(FP), SI
	MOVQ	$0, DX
	MOVQ	$0, R10
	MOVQ    $0, R8
	// Copy mp, gp, fn off parent stack for use by child.
	MOVQ	mp+16(FP), R13
	MOVQ	gp+24(FP), R9
	MOVQ	fn+32(FP), R12
	CMPQ	R13, $0    // m
	JEQ	nog1
	CMPQ	R9, $0    // g
	JEQ	nog1
	LEAQ	m_tls(R13), R8
	// GOOS=cosmo's amd64 TLS references resolve against FS:0, so the new
	// thread's TLS base must point at m_tls itself rather than the Linux
	// -8(FS) convention used by native GOOS=linux binaries.
	ORQ 	$0x00080000, DI //add flag CLONE_SETTLS(0x00080000) to call clone
nog1:
	MOVL	$SYS_clone, AX
	SYSCALL

	// In parent, return.
	CMPQ	AX, $0
	JEQ	3(PC)
	MOVL	AX, ret+40(FP)
	RET

	// In child, on new stack.
	MOVQ	SI, SP

	// If g or m are nil, skip Go-related setup.
	CMPQ	R13, $0    // m
	JEQ	nog2
	CMPQ	R9, $0    // g
	JEQ	nog2

	// Initialize m->procid to Linux tid
	MOVL	$SYS_gettid, AX
	SYSCALL
	MOVQ	AX, m_procid(R13)

	// In child, set up new stack
	MOVQ	R13, g_m(R9)
	MOVQ	R9, R14 // set g register
	CALL	runtime·save_g(SB)
	CALL	runtime·stackcheck(SB)

nog2:
	// Call fn. This is the PC of an ABI0 function.
	CALL	R12

	// It shouldn't return. If it does, exit that thread.
	MOVL	$111, DI
	MOVL	$SYS_exit, AX
	SYSCALL
	JMP	-3(PC)	// keep exiting

TEXT runtime·sigaltstack(SB),NOSPLIT,$64
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	sigaltstack_darwin
	MOVQ	new+0(FP), DI
	MOVQ	old+8(FP), SI
	MOVQ	$SYS_sigaltstack, AX
	SYSCALL
	CMPQ	AX, $0xfffffffffffff001
	JLS	2(PC)
	MOVL	$0xf1, 0xf1  // crash
	RET
sigaltstack_darwin:
	MOVQ	old+8(FP), R8
	MOVQ	R8, 24(SP)
	MOVQ	new+0(FP), R9
	TESTQ	R9, R9
	JEQ	sigaltstack_darwin_nonew
	MOVQ	0(R9), AX
	MOVQ	AX, 0(SP)	// Darwin ss_sp
	MOVQ	16(R9), AX
	MOVQ	AX, 8(SP)	// Darwin ss_size
	MOVL	8(R9), AX	// Cosmopolitan ss_flags
	XORL	DX, DX
	TESTL	$2, AX		// Cosmopolitan _SS_DISABLE
	JZ	sigaltstack_darwin_newflags_done
	MOVL	$4, DX		// Darwin _SS_DISABLE
	MOVQ	8(SP), AX
	TESTQ	AX, AX
	JNZ	sigaltstack_darwin_newflags_done
	MOVQ	$32768, 8(SP)	// Darwin rejects SS_DISABLE with size == 0.
sigaltstack_darwin_newflags_done:
	MOVL	DX, 16(SP)	// Darwin ss_flags
	LEAQ	0(SP), DI
	JMP	sigaltstack_darwin_have_new
sigaltstack_darwin_nonew:
	XORQ	DI, DI
sigaltstack_darwin_have_new:
	MOVQ	24(SP), R8
	TESTQ	R8, R8
	JEQ	sigaltstack_darwin_noold
	LEAQ	32(SP), SI
	JMP	sigaltstack_darwin_call
sigaltstack_darwin_noold:
	XORQ	SI, SI
sigaltstack_darwin_call:
	MOVQ	$SYS_darwin_sigaltstack, AX
	SYSCALL
	JCC	sigaltstack_darwin_ok
	MOVL	$0xf1, 0xf1  // crash
sigaltstack_darwin_ok:
	MOVQ	24(SP), R8
	TESTQ	R8, R8
	JEQ	sigaltstack_darwin_ret
	MOVQ	32(SP), AX
	MOVQ	AX, 0(R8)	// Cosmopolitan ss_sp
	MOVQ	40(SP), AX
	MOVQ	AX, 16(R8)	// Cosmopolitan ss_size
	MOVL	48(SP), AX	// Darwin ss_flags
	XORL	DX, DX
	TESTL	$4, AX		// Darwin _SS_DISABLE
	JZ	sigaltstack_darwin_oldflags_done
	MOVL	$2, DX		// Cosmopolitan _SS_DISABLE
sigaltstack_darwin_oldflags_done:
	MOVL	DX, 8(R8)	// Cosmopolitan ss_flags
sigaltstack_darwin_ret:
	RET

// set tls base to DI
TEXT runtime·settls(SB),NOSPLIT,$32
	MOVL	runtime·libc___hostos(SB), AX
	TESTL	$8, AX		// _HOSTXNU = 8
	JNZ	settls_darwin
	TESTL	$4, AX		// _HOSTWINDOWS = 4
	JNZ	settls_windows
	MOVQ	runtime·tls_g(SB), CX
	CMPQ	CX, $16
	JNE	settls_windows
	TESTL	$32, AX		// _HOSTFREEBSD = 32
	JNZ	settls_ok
	// Linux: use arch_prctl to set FS base
	MOVQ	DI, SI
	MOVQ	$0x1002, DI	// ARCH_SET_FS
	MOVQ	$SYS_arch_prctl, AX
	SYSCALL
	CMPQ	AX, $0xfffffffffffff001
	JLS	settls_ok
	MOVL	$0xf1, 0xf1  // crash
	RET

settls_darwin:
	// Darwin already provides the pthread TLS block for this thread.
	// Cosmo/amd64 uses Darwin's reserved Go slot in the pthread block.
	RET
settls_windows:
	MOVQ	runtime·tls_g(SB), CX
	MOVQ	DI, 0(CX)(GS)
	RET
settls_ok:
	RET

TEXT runtime·wintls(SB),NOSPLIT,$0
	MOVQ	SP, AX
	ANDQ	$~15, SP
	SUBQ	$48, SP
	MOVQ	AX, 32(SP)
	MOVQ	runtime·_TlsAlloc(SB), AX
	CALL	AX
	MOVQ	32(SP), SP

	MOVQ	AX, CX
	CMPQ	CX, $64
	JB	wintls_ok
	MOVQ	$0x28, CX	// TEB_ArbitraryPtr
	JMP	wintls_set
wintls_ok:
	SHLQ	$3, CX
	ADDQ	$0x1480, CX	// TEB_TlsSlots
wintls_set:
	MOVQ	CX, runtime·tls_g(SB)
	RET

TEXT runtime·osyield(SB),NOSPLIT,$0
	MOVL	runtime·libc___hostos(SB), CX
	TESTL	$_HOSTWINDOWS, CX
	JNZ	osyield_windows
	CMPL	CX, $_HOSTXNU
	JEQ	osyield_darwin
	MOVL	$SYS_sched_yield, AX
	SYSCALL
	RET
osyield_windows:
	// A raw Linux syscall is fatal under x64 emulation on Windows ARM64
	// (xtajit fail-fasts with c0000409). Use the Win32 equivalent instead.
	MOVQ	SP, BX
	ANDQ	$~15, SP
	SUBQ	$32, SP
	MOVQ	runtime·_SwitchToThread(SB), AX
	CALL	AX
	MOVQ	BX, SP
	RET
osyield_darwin:
	// macOS: sched_yield is BSD class 0x2000000 | 336.
	MOVL	$(0x2000000+336), AX
	SYSCALL
	RET

TEXT runtime·sched_getaffinity(SB),NOSPLIT,$0
	MOVQ	pid+0(FP), DI
	MOVQ	len+8(FP), SI
	MOVQ	buf+16(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	sched_getaffinity_darwin
	MOVL	$SYS_sched_getaffinity, AX
	SYSCALL
	MOVL	AX, ret+24(FP)
	RET
sched_getaffinity_darwin:
	// macOS: sched_getaffinity not available, fill buffer with 0xFF
	MOVQ	buf+16(FP), DI
	MOVQ	len+8(FP), CX
	MOVL	$0xFF, AX
	XORL	DX, DX
affinity_loop:
	CMPQ	DX, CX
	JGE	affinity_done
	MOVB	AL, (DI)(DX*1)
	INCQ	DX
	JMP	affinity_loop
affinity_done:
	MOVQ	CX, ret+24(FP)
	RET

// int access(const char *name, int mode)
TEXT runtime·access(SB),NOSPLIT,$0
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	access_darwin
	MOVL	$AT_FDCWD, DI
	MOVQ	name+0(FP), SI
	MOVL	mode+8(FP), DX
	MOVL	$0, R10
	MOVL	$SYS_faccessat, AX
	SYSCALL
	MOVL	AX, ret+16(FP)
	RET
access_darwin:
	MOVL	$AT_FDCWD, DI
	MOVQ	name+0(FP), SI
	MOVL	mode+8(FP), DX
	MOVL	$0, R10
	MOVL	$(0x2000000+463), AX
	SYSCALL
	JCS	access_darwin_err
	MOVL	$0, AX
	MOVL	AX, ret+16(FP)
	RET
access_darwin_err:
	NEGQ	AX
	MOVL	AX, ret+16(FP)
	RET

// int connect(int fd, const struct sockaddr *addr, socklen_t addrlen)
TEXT runtime·connect(SB),NOSPLIT,$0-28
	MOVL	fd+0(FP), DI
	MOVQ	addr+8(FP), SI
	MOVL	len+16(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	connect_darwin
	MOVL	$SYS_connect, AX
	SYSCALL
	MOVL	AX, ret+24(FP)
	RET
connect_darwin:
	MOVL	$(0x2000000+98), AX
	SYSCALL
	JCS	connect_darwin_err
	MOVL	$0, AX
	MOVL	AX, ret+24(FP)
	RET
connect_darwin_err:
	NEGQ	AX
	MOVL	AX, ret+24(FP)
	RET

// int socket(int domain, int typ, int prot)
TEXT runtime·socket(SB),NOSPLIT,$0-20
	MOVL	domain+0(FP), DI
	MOVL	typ+4(FP), SI
	MOVL	prot+8(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	socket_darwin
	MOVL	$SYS_socket, AX
	SYSCALL
	MOVL	AX, ret+16(FP)
	RET
socket_darwin:
	MOVL	$(0x2000000+97), AX
	SYSCALL
	JCS	socket_darwin_err
	MOVL	AX, ret+16(FP)
	RET
socket_darwin_err:
	NEGQ	AX
	MOVL	AX, ret+16(FP)
	RET

// func sbrk0() uintptr
TEXT runtime·sbrk0(SB),NOSPLIT,$0-8
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JEQ	sbrk0_darwin
	MOVL	$0, DI
	MOVL	$SYS_brk, AX
	SYSCALL
	MOVQ	AX, ret+0(FP)
	RET
sbrk0_darwin:
	MOVL	$0, DI
	MOVL	$SYS_darwin_brk, AX
	SYSCALL
	MOVQ	AX, ret+0(FP)
	RET

// callCgoMmap/callCgoMunmap are only called when cgo is enabled.
// With CGO_ENABLED=0, _cgo_mmap is nil and these are never reached.
// Stub implementations that trap if somehow called.
TEXT runtime·callCgoMmap(SB),NOSPLIT,$0
	INT	$3
	RET

TEXT runtime·callCgoMunmap(SB),NOSPLIT,$0
	INT	$3
	RET

// kqueue/kevent Darwin syscall wrappers.
// These are only ever called on macOS. On Linux, cosmo/amd64 uses
// epoll in netpoll_cosmo_epoll.go and these shims are never reached.

TEXT runtime·isDarwin(SB),NOSPLIT|NOFRAME,$0
	MOVL	runtime·libc___hostos(SB), AX
	CMPL	AX, $_HOSTXNU
	SETEQ	AX
	RET

// func kqueue() int32
TEXT runtime·kqueue(SB),NOSPLIT,$0-4
	MOVL	$SYS_darwin_kqueue, AX
	SYSCALL
	JCC	kqueue_ok
	NEGL	AX
kqueue_ok:
	MOVL	AX, ret+0(FP)
	RET

// func kevent(kq int32, ch *keventt, nch int32, ev *keventt, nev int32, ts *timespec) int32
TEXT runtime·kevent(SB),NOSPLIT,$0-52
	MOVL	kq+0(FP), DI
	MOVQ	ch+8(FP), SI
	MOVL	nch+16(FP), DX
	MOVQ	ev+24(FP), R10
	MOVL	nev+32(FP), R8
	MOVQ	ts+40(FP), R9
	MOVL	$SYS_darwin_kevent, AX
	SYSCALL
	JCC	kevent_ok
	NEGL	AX
kevent_ok:
	MOVL	AX, ret+48(FP)
	RET

// syslib_call*_trampoline: these are called from Go via
// asmcgocall+FuncPCABI0 on amd64. The ABI must be ABI0 (System V)
// because asmcgocall is itself a System V caller. On arm64 the
// distinction does not exist, but on amd64 we must spell the entry
// with the right ABI marker.

TEXT runtime·syslib_call2_trampoline<ABI0>(SB),NOSPLIT,$0
	// asmcgocall enters the trampoline using the host SysV ABI, so DI
	// carries the pointer to syslibCall2Args. Preserve RBX because it is
	// callee-saved in the SysV ABI, and use the push to keep SP aligned
	// before calling into Darwin/libSystem.
	PUSHQ	BX
	// asmcgocall enters with RSP%16 == 0 (SysV); PUSHQ leaves it at 8.
	// libSystem is not a raw syscall: it may use aligned SSE stores such
	// as movaps on the caller frame (posix_spawn+78), which faults with
	// #GP -> EXC_I386_GPFLT unless RSP is 16-byte aligned at CALL.
	SUBQ	$8, SP
	MOVQ	DI, BX		// arg pointer into BX (callee-saved)
	MOVQ	(BX), AX	// fn
	MOVQ	8(BX), DI	// a1
	MOVQ	16(BX), SI	// a2
	CALL	AX
	MOVQ	AX, 24(BX)	// store return value into call.r0
	ADDQ	$8, SP
	POPQ	BX
	RET

TEXT runtime·syslib_call3_trampoline<ABI0>(SB),NOSPLIT,$0
	PUSHQ	BX
	// asmcgocall enters with RSP%16 == 0 (SysV); PUSHQ leaves it at 8.
	// libSystem is not a raw syscall: it may use aligned SSE stores such
	// as movaps on the caller frame (posix_spawn+78), which faults with
	// #GP -> EXC_I386_GPFLT unless RSP is 16-byte aligned at CALL.
	SUBQ	$8, SP
	MOVQ	DI, BX		// arg pointer into BX (callee-saved)
	MOVQ	(BX), AX	// fn
	MOVQ	8(BX), DI	// a1
	MOVQ	16(BX), SI	// a2
	MOVQ	24(BX), DX	// a3
	CALL	AX
	MOVQ	AX, 32(BX)	// store return value into call.r0
	ADDQ	$8, SP
	POPQ	BX
	RET

TEXT runtime·syslib_call6_trampoline<ABI0>(SB),NOSPLIT,$0
	PUSHQ	BX
	// asmcgocall enters with RSP%16 == 0 (SysV); PUSHQ leaves it at 8.
	// libSystem is not a raw syscall: it may use aligned SSE stores such
	// as movaps on the caller frame (posix_spawn+78), which faults with
	// #GP -> EXC_I386_GPFLT unless RSP is 16-byte aligned at CALL.
	SUBQ	$8, SP
	MOVQ	DI, BX		// arg pointer into BX (callee-saved)
	MOVQ	(BX), AX	// fn
	MOVQ	8(BX), DI	// a1
	MOVQ	16(BX), SI	// a2
	MOVQ	24(BX), DX	// a3
	MOVQ	32(BX), CX	// a4
	MOVQ	40(BX), R8	// a5
	MOVQ	48(BX), R9	// a6
	CALL	AX
	MOVQ	AX, 56(BX)	// store return value into call.r0
	ADDQ	$8, SP
	POPQ	BX
	RET

GLOBL runtime·syslib_call2_trampoline_addr(SB), RODATA, $8
DATA runtime·syslib_call2_trampoline_addr(SB)/8, $runtime·syslib_call2_trampoline<ABI0>(SB)
GLOBL runtime·syslib_call3_trampoline_addr(SB), RODATA, $8
DATA runtime·syslib_call3_trampoline_addr(SB)/8, $runtime·syslib_call3_trampoline<ABI0>(SB)
GLOBL runtime·syslib_call6_trampoline_addr(SB), RODATA, $8
DATA runtime·syslib_call6_trampoline_addr(SB)/8, $runtime·syslib_call6_trampoline<ABI0>(SB)

TEXT runtime·cosmo_darwin_clock_gettime_trampoline<ABI0>(SB),NOSPLIT,$0
	PUSHQ	BX
	// asmcgocall enters with RSP%16 == 0 (SysV); PUSHQ leaves it at 8.
	// libSystem is not a raw syscall: it may use aligned SSE stores such
	// as movaps on the caller frame (posix_spawn+78), which faults with
	// #GP -> EXC_I386_GPFLT unless RSP is 16-byte aligned at CALL.
	SUBQ	$8, SP
	MOVQ	DI, BX
	MOVL	0(BX), DI
	MOVQ	8(BX), SI
	MOVQ	runtime·libc___syslib(SB), AX
	MOVQ	24(AX), AX
	CALL	AX
	MOVQ	AX, 16(BX)
	ADDQ	$8, SP
	POPQ	BX
	RET

// func cosmoDarwinClockGettimeABI(clock int32, ts *timespec) int64
TEXT runtime·cosmoDarwinClockGettimeABI(SB),NOSPLIT,$0-24
	MOVL	clock+0(FP), DI
	MOVQ	ts+8(FP), SI
	MOVQ	runtime·libc___syslib(SB), AX
	MOVQ	24(AX), AX
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	AX
	MOVQ	BX, SP
	MOVQ	AX, ret+16(FP)
	RET

// func cosmoDarwinNanosleepABI(req *timespec, rem *timespec) int64
TEXT runtime·cosmoDarwinNanosleepABI(SB),NOSPLIT,$0-24
	MOVQ	req+0(FP), DI
	MOVQ	rem+8(FP), SI
	MOVQ	runtime·libc___syslib(SB), AX
	MOVQ	32(AX), AX
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	AX
	MOVQ	BX, SP
	MOVQ	AX, ret+16(FP)
	RET

TEXT runtime·cosmo_darwin_dlsym_trampoline<ABI0>(SB),NOSPLIT,$0
	PUSHQ	BX
	// asmcgocall enters with RSP%16 == 0 (SysV); PUSHQ leaves it at 8.
	// libSystem is not a raw syscall: it may use aligned SSE stores such
	// as movaps on the caller frame (posix_spawn+78), which faults with
	// #GP -> EXC_I386_GPFLT unless RSP is 16-byte aligned at CALL.
	SUBQ	$8, SP
	MOVQ	DI, BX
	MOVQ	0(BX), DI
	MOVQ	8(BX), SI
	MOVQ	cosmoDarwinDlsymFn(SB), AX
	CALL	AX
	MOVQ	AX, 16(BX)
	ADDQ	$8, SP
	POPQ	BX
	RET

TEXT runtime·cosmo_darwin_pthread_key_create_trampoline<ABI0>(SB),NOSPLIT,$0
	PUSHQ	BX
	// asmcgocall enters with RSP%16 == 0 (SysV); PUSHQ leaves it at 8.
	// libSystem is not a raw syscall: it may use aligned SSE stores such
	// as movaps on the caller frame (posix_spawn+78), which faults with
	// #GP -> EXC_I386_GPFLT unless RSP is 16-byte aligned at CALL.
	SUBQ	$8, SP
	MOVQ	DI, BX
	MOVQ	0(BX), DI
	MOVQ	8(BX), SI
	MOVQ	cosmoDarwinTLSKeyCreateFn(SB), AX
	CALL	AX
	ADDQ	$8, SP
	POPQ	BX
	RET

TEXT runtime·cosmo_darwin_pthread_setspecific_trampoline<ABI0>(SB),NOSPLIT,$0
	PUSHQ	BX
	// asmcgocall enters with RSP%16 == 0 (SysV); PUSHQ leaves it at 8.
	// libSystem is not a raw syscall: it may use aligned SSE stores such
	// as movaps on the caller frame (posix_spawn+78), which faults with
	// #GP -> EXC_I386_GPFLT unless RSP is 16-byte aligned at CALL.
	SUBQ	$8, SP
	MOVQ	DI, BX
	MOVQ	0(BX), DI
	MOVQ	8(BX), SI
	MOVQ	cosmoDarwinTLSSetspecificFn(SB), AX
	CALL	AX
	ADDQ	$8, SP
	POPQ	BX
	RET

// readTLSBase reads Darwin's x86_64 pthread base from %gs:0.
TEXT runtime·readTLSBase(SB),NOSPLIT|NOFRAME,$0-8
	BYTE $0x65; BYTE $0x48; BYTE $0x8B; BYTE $0x04; BYTE $0x25
	BYTE $0x00; BYTE $0x00; BYTE $0x00; BYTE $0x00
	MOVQ	AX, ret+0(FP)
	RET

// -------------------------------------------------------------------
// Phase 1.2: Functions present on arm64, now added to amd64.
// -------------------------------------------------------------------

// func fcntl(fd, cmd, arg int) (ret int, errno int)
TEXT runtime·fcntl(SB),NOSPLIT|NOFRAME,$0-20
	MOVL	fd+0(FP), DI
	MOVL	cmd+4(FP), SI
	MOVL	arg+8(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JNE	fcntl_linux
	MOVL	$SYS_darwin_fcntl, AX
	SYSCALL
	JCS	fcntl_darwin_err
	MOVL	AX, ret+12(FP)
	MOVL	$0, errno+16(FP)
	RET
fcntl_darwin_err:
	NEGL	AX
	MOVL	AX, errno+16(FP)
	MOVL	$-1, ret+12(FP)
	RET
fcntl_linux:
	MOVL	$25, AX
	SYSCALL
	CMPQ	AX, $0xfffffffffffff001
	JLS	fcntl_linux_ok
	NEGL	AX
	MOVL	AX, errno+16(FP)
	MOVL	$-1, ret+12(FP)
	RET
fcntl_linux_ok:
	MOVL	AX, ret+12(FP)
	MOVL	$0, errno+16(FP)
	RET

// func mprotect(addr unsafe.Pointer, n uintptr, prot int) (ret int, errno int)
TEXT runtime·mprotect(SB),NOSPLIT|NOFRAME,$0-28
	MOVQ	addr+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVL	prot+16(FP), DX
	MOVL	runtime·libc___hostos(SB), CX
	CMPL	CX, $_HOSTXNU
	JNE	mprotect_linux
	MOVL	$SYS_darwin_mprotect, AX
	SYSCALL
	JCS	mprotect_darwin_err
	MOVL	AX, ret+20(FP)
	MOVL	$0, errno+24(FP)
	RET
mprotect_darwin_err:
	NEGL	AX
	MOVL	AX, errno+24(FP)
	MOVL	$-1, ret+20(FP)
	RET
mprotect_linux:
	MOVL	$10, AX
	SYSCALL
	CMPQ	AX, $0xfffffffffffff001
	JLS	mprotect_linux_ok
	NEGL	AX
	MOVL	AX, errno+24(FP)
	MOVL	$-1, ret+20(FP)
	RET
mprotect_linux_ok:
	MOVL	AX, ret+20(FP)
	MOVL	$0, errno+24(FP)
	RET

// func sigactionDarwinHost(sig int, new, old *sigactiont) int32
TEXT runtime·sigactionDarwinHost(SB),NOSPLIT|NOFRAME,$0-28
	MOVL	sig+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVQ	runtime·libc___syslib(SB), R8
	MOVQ	SYSLIB_SIGACTION(R8), R8
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	R8
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// func pthreadSigmaskDarwinHost(how int, set, oset *sigset_t) int32
TEXT runtime·pthreadSigmaskDarwinHost(SB),NOSPLIT|NOFRAME,$0-28
	MOVL	how+0(FP), DI
	MOVQ	set+8(FP), SI
	MOVQ	oset+16(FP), DX
	MOVQ	runtime·libc___syslib(SB), R8
	MOVQ	SYSLIB_PTHREAD_SIGMASK(R8), R8
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	R8
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// func pthread_create_trampoline(mp unsafe.Pointer) int32
TEXT runtime·pthread_create_trampoline(SB),NOSPLIT,$16-12
	MOVQ	mp+0(FP), R12
	MOVQ	runtime·libc___syslib(SB), R8
	MOVQ	SYSLIB_PTHREAD_CREATE(R8), R8
	MOVQ	SP, DI		// &thread
	XORL	SI, SI		// attr = NULL
	LEAQ	runtime·darwinThreadEntry(SB), DX	// start_routine
	MOVQ	R12, CX		// arg = mp
	CALL	R8
	MOVL	AX, ret+8(FP)
	RET

// func dispatch_semaphore_create(value uintptr) uintptr
TEXT runtime·dispatch_semaphore_create(SB),NOSPLIT|NOFRAME,$0-16
	MOVQ	runtime·libc___syslib(SB), R8
	MOVQ	SYSLIB_DISPATCH_SEMAPHORE_CREATE(R8), R8
	MOVQ	value+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	R8
	MOVQ	BX, SP
	MOVQ	AX, ret+8(FP)
	RET

// func dispatch_semaphore_signal(sema uintptr) uintptr
TEXT runtime·dispatch_semaphore_signal(SB),NOSPLIT|NOFRAME,$0-16
	MOVQ	runtime·libc___syslib(SB), R8
	MOVQ	SYSLIB_DISPATCH_SEMAPHORE_SIGNAL(R8), R8
	MOVQ	sema+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	R8
	MOVQ	BX, SP
	MOVQ	AX, ret+8(FP)
	RET

// func dispatch_semaphore_wait(sema, timeout uintptr) uintptr
TEXT runtime·dispatch_semaphore_wait(SB),NOSPLIT|NOFRAME,$0-24
	MOVQ	runtime·libc___syslib(SB), R8
	MOVQ	SYSLIB_DISPATCH_SEMAPHORE_WAIT(R8), R8
	MOVQ	sema+0(FP), DI
	MOVQ	timeout+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	R8
	MOVQ	BX, SP
	MOVQ	AX, ret+16(FP)
	RET

// func dispatch_release(sema uintptr)
TEXT runtime·dispatch_release(SB),NOSPLIT|NOFRAME,$0-8
	MOVQ	runtime·libc___syslib(SB), R8
	MOVQ	SYSLIB_DISPATCH_RELEASE(R8), R8
	MOVQ	sema+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	R8
	MOVQ	BX, SP
	RET

// func dispatch_walltime(delta uintptr) uintptr
TEXT runtime·dispatch_walltime(SB),NOSPLIT|NOFRAME,$0-16
	MOVQ	runtime·libc___syslib(SB), R8
	MOVQ	SYSLIB_DISPATCH_WALLTIME(R8), R8
	XORL	DI, DI		// ts = NULL
	MOVQ	delta+0(FP), SI
	MOVQ	SP, BX
	ANDQ	$~15, SP
	CALL	R8
	MOVQ	BX, SP
	MOVQ	AX, ret+8(FP)
	RET

// func cosmoStdcallC(call *cosmoHostCall)
// Same as cosmoStdcall but follows the cosmo host calling convention used by
// asmcgocall (argument in DI) so it can be invoked through cgocall. That
// releases the P for the duration of the call, which matters for blocking
// operations (pipe reads, process waits) that would otherwise pin every P and
// deadlock the scheduler.
TEXT runtime·cosmoStdcallC(SB),NOSPLIT,$16-0
	MOVQ	DI, CX		// call pointer (asmcgocall passes arg in DI)
	MOVQ	SP, AX
	ANDQ	$~15, SP
	MOVQ	AX, 8(SP)
	MOVQ	CX, 0(SP)

	MOVQ	cosmoHostCall_Fn(CX), AX
	MOVQ	cosmoHostCall_Args(CX), SI
	MOVQ	cosmoHostCall_N(CX), CX
	MOVQ	SI, R10

	SUBQ	$(42*8), SP

	CMPL	CX, $0
	JE	cosmoC_0args
	CMPL	CX, $1
	JE	cosmoC_1args
	CMPL	CX, $2
	JE	cosmoC_2args
	CMPL	CX, $3
	JE	cosmoC_3args
	CMPL	CX, $4
	JE	cosmoC_4args

	CMPL	CX, $42
	JLE	2(PC)
	INT	$3

	SUBQ	$4, CX
	LEAQ	32(SP), DI
	LEAQ	32(R10), SI
	CLD
	REP; MOVSQ
	MOVQ	R10, SI

cosmoC_4args:
	MOVQ	24(SI), R9
cosmoC_3args:
	MOVQ	16(SI), R8
cosmoC_2args:
	MOVQ	8(SI), DX
cosmoC_1args:
	MOVQ	0(SI), CX
cosmoC_0args:
	CALL	AX
	ADDQ	$(42*8), SP
	MOVQ	0(SP), CX
	MOVQ	8(SP), SP
	MOVQ	AX, cosmoHostCall_R1(CX)
	MOVQ	0x30(GS), DX	// TEB pointer
	MOVL	0x68(DX), DX	// TEB.LastErrorValue
	MOVQ	DX, cosmoHostCall_Err(CX)
	RET

// func cosmoStdcall(call *cosmoHostCall)
TEXT runtime·cosmoStdcall(SB),NOSPLIT,$16-8
	MOVQ	call+0(FP), CX
	MOVQ	SP, AX
	ANDQ	$~15, SP
	MOVQ	AX, 8(SP)
	MOVQ	CX, 0(SP)

	MOVQ	cosmoHostCall_Fn(CX), AX
	MOVQ	cosmoHostCall_Args(CX), SI
	MOVQ	cosmoHostCall_N(CX), CX
	MOVQ	SI, R10

	SUBQ	$(42*8), SP

	CMPL	CX, $0
	JE	cosmo_0args
	CMPL	CX, $1
	JE	cosmo_1args
	CMPL	CX, $2
	JE	cosmo_2args
	CMPL	CX, $3
	JE	cosmo_3args
	CMPL	CX, $4
	JE	cosmo_4args

	CMPL	CX, $42
	JLE	2(PC)
	INT	$3

	SUBQ	$4, CX
	LEAQ	32(SP), DI
	LEAQ	32(R10), SI
	CLD
	REP; MOVSQ
	MOVQ	R10, SI

cosmo_4args:
	MOVQ	24(SI), R9
cosmo_3args:
	MOVQ	16(SI), R8
cosmo_2args:
	MOVQ	8(SI), DX
cosmo_1args:
	MOVQ	0(SI), CX
cosmo_0args:
	CALL	AX
	ADDQ	$(42*8), SP
	MOVQ	0(SP), CX
	MOVQ	8(SP), SP
	MOVQ	AX, cosmoHostCall_R1(CX)
	// Capture GetLastError before returning to Go: the value lives in the
	// thread's TEB and the goroutine may be preempted and resume on another
	// M before Go code can query it.
	MOVQ	0x30(GS), DX	// TEB pointer
	MOVL	0x68(DX), DX	// TEB.LastErrorValue
	MOVQ	DX, cosmoHostCall_Err(CX)
	RET

// func cosmoHostThreadStart() uintptr
TEXT runtime·cosmoHostThreadStart(SB),NOSPLIT|NOFRAME,$0-8
	MOVQ	$runtime·tstart_stdcall(SB), AX
	MOVQ	AX, ret+0(FP)
	RET

// uint32 tstart_stdcall(M *newm);
TEXT runtime·tstart_stdcall(SB),NOSPLIT|NOFRAME,$0
	PUSH_REGS_HOST_TO_ABI0()
	MOVQ	m_g0(CX), DX
	MOVQ	SP, AX
	MOVQ	AX, (g_stack+stack_hi)(DX)
	SUBQ	$(64*1024), AX
	MOVQ	AX, (g_stack+stack_lo)(DX)
	ADDQ	$const_stackGuard, AX
	MOVQ	AX, g_stackguard0(DX)
	MOVQ	AX, g_stackguard1(DX)
	LEAQ	m_tls(CX), DI
	MOVQ	CX, g_m(DX)
	MOVL	runtime·libc___hostos(SB), AX
	TESTL	$_HOSTWINDOWS, AX
	JNZ	tstart_windows_tls
	MOVQ	DX, g(DI)
	CALL	runtime·settls(SB)
	JMP	tstart_tls_done
tstart_windows_tls:
	MOVQ	DX, R14
	CALL	runtime·save_g(SB)
tstart_tls_done:
	CALL	runtime·stackcheck(SB)
	CALL	runtime·mstart(SB)
	POP_REGS_HOST_TO_ABI0()
	XORL	AX, AX
	RET
