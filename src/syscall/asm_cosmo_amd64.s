// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "textflag.h"

#define SYS_READ_LINUX   0
#define SYS_WRITE_LINUX  1
#define SYS_CLOSE_LINUX  3
#define SYS_OPENAT_LINUX 257
#define SYS_KILL_LINUX   62
#define AT_FDCWD         -100

#define SYS_READ_DARWIN   0x2000000+3
#define SYS_WRITE_DARWIN  0x2000000+4
#define SYS_CLOSE_DARWIN  0x2000000+6
#define SYS_OPENAT_DARWIN 0x2000000+463
#define SYS_KILL_DARWIN   0x2000000+37
#define DARWIN_AT_FDCWD   -2

// Darwin stat syscall numbers (direct, not through translation table).
// On x86_64 the syscall class prefix is part of the trap number.
#define SYS_DARWIN_STAT    0x2000000+338
#define SYS_DARWIN_FSTAT   0x2000000+339
#define SYS_DARWIN_LSTAT   0x2000000+340
#define SYS_DARWIN_FSTATAT 0x2000000+470

// func darwinFstatat(dirfd int, path *byte, buf *byte, flags int) int32
// Returns 0 on success, errno on error.
TEXT ·darwinFstatat(SB),NOSPLIT,$0-36
	MOVQ	dirfd+0(FP), DI
	MOVQ	path+8(FP), SI
	MOVQ	buf+16(FP), DX
	MOVQ	flags+24(FP), R10
	MOVQ	$SYS_DARWIN_FSTATAT, AX
	SYSCALL
	JCS	darwin_fstatat_err
	MOVL	$0, ret+32(FP)
	RET
darwin_fstatat_err:
	CALL	darwin_errno_to_cosmo<>(SB)
	MOVL	AX, ret+32(FP)
	RET

// func darwinStat(path *byte, buf *byte) int32
TEXT ·darwinStat(SB),NOSPLIT,$0-20
	MOVQ	path+0(FP), DI
	MOVQ	buf+8(FP), SI
	MOVQ	$SYS_DARWIN_STAT, AX
	SYSCALL
	JCS	darwin_stat_err
	MOVL	$0, ret+16(FP)
	RET
darwin_stat_err:
	CALL	darwin_errno_to_cosmo<>(SB)
	MOVL	AX, ret+16(FP)
	RET

// func darwinFstat(fd int, buf *byte) int32
TEXT ·darwinFstat(SB),NOSPLIT,$0-20
	MOVQ	fd+0(FP), DI
	MOVQ	buf+8(FP), SI
	MOVQ	$SYS_DARWIN_FSTAT, AX
	SYSCALL
	JCS	darwin_fstat_err
	MOVL	$0, ret+16(FP)
	RET
darwin_fstat_err:
	CALL	darwin_errno_to_cosmo<>(SB)
	MOVL	AX, ret+16(FP)
	RET

// func darwinLstat(path *byte, buf *byte) int32
TEXT ·darwinLstat(SB),NOSPLIT,$0-20
	MOVQ	path+0(FP), DI
	MOVQ	buf+8(FP), SI
	MOVQ	$SYS_DARWIN_LSTAT, AX
	SYSCALL
	JCS	darwin_lstat_err
	MOVL	$0, ret+16(FP)
	RET
darwin_lstat_err:
	CALL	darwin_errno_to_cosmo<>(SB)
	MOVL	AX, ret+16(FP)
	RET

// Translate Darwin/XNU errno values to Cosmopolitan/Linux errno values.
// Input/output in AX.
TEXT darwin_errno_to_cosmo<>(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$1, CX		// EPERM
	CMPQ	CX, AX
	JEQ	darwin_eperm
	MOVQ	$2, CX		// ENOENT
	CMPQ	CX, AX
	JEQ	darwin_enoent
	MOVQ	$4, CX		// EINTR
	CMPQ	CX, AX
	JEQ	darwin_eintr
	MOVQ	$5, CX		// EIO
	CMPQ	CX, AX
	JEQ	darwin_eio
	MOVQ	$9, CX		// EBADF
	CMPQ	CX, AX
	JEQ	darwin_ebadf
	MOVQ	$12, CX		// ENOMEM
	CMPQ	CX, AX
	JEQ	darwin_enomem
	MOVQ	$13, CX		// EACCES
	CMPQ	CX, AX
	JEQ	darwin_eacces
	MOVQ	$14, CX		// EFAULT
	CMPQ	CX, AX
	JEQ	darwin_efault
	MOVQ	$17, CX		// EEXIST
	CMPQ	CX, AX
	JEQ	darwin_eexist
	MOVQ	$20, CX		// ENOTDIR
	CMPQ	CX, AX
	JEQ	darwin_enotdir
	MOVQ	$21, CX		// EISDIR
	CMPQ	CX, AX
	JEQ	darwin_eisdir
	MOVQ	$22, CX		// EINVAL
	CMPQ	CX, AX
	JEQ	darwin_einval
	MOVQ	$23, CX		// ENFILE
	CMPQ	CX, AX
	JEQ	darwin_enfile
	MOVQ	$24, CX		// EMFILE
	CMPQ	CX, AX
	JEQ	darwin_emfile
	MOVQ	$28, CX		// ENOSPC
	CMPQ	CX, AX
	JEQ	darwin_enospc
	MOVQ	$30, CX		// EROFS
	CMPQ	CX, AX
	JEQ	darwin_erofs
	MOVQ	$34, CX		// ERANGE
	CMPQ	CX, AX
	JEQ	darwin_erange
	MOVQ	$35, CX		// EAGAIN / EWOULDBLOCK
	CMPQ	CX, AX
	JEQ	darwin_eagain
	MOVQ	$36, CX		// EINPROGRESS
	CMPQ	CX, AX
	JEQ	darwin_einprogress
	MOVQ	$37, CX		// EALREADY
	CMPQ	CX, AX
	JEQ	darwin_ealready
	MOVQ	$43, CX		// EPROTONOSUPPORT
	CMPQ	CX, AX
	JEQ	darwin_eprotonosupport
	MOVQ	$45, CX		// EOPNOTSUPP
	CMPQ	CX, AX
	JEQ	darwin_eopnotsupp
	MOVQ	$48, CX		// EADDRINUSE
	CMPQ	CX, AX
	JEQ	darwin_eaddrinuse
	MOVQ	$49, CX		// EADDRNOTAVAIL
	CMPQ	CX, AX
	JEQ	darwin_eaddrnotavail
	MOVQ	$53, CX		// ECONNABORTED
	CMPQ	CX, AX
	JEQ	darwin_econnaborted
	MOVQ	$54, CX		// ECONNRESET
	CMPQ	CX, AX
	JEQ	darwin_econnreset
	MOVQ	$56, CX		// EISCONN
	CMPQ	CX, AX
	JEQ	darwin_eisconn
	MOVQ	$57, CX		// ENOTCONN
	CMPQ	CX, AX
	JEQ	darwin_enotconn
	MOVQ	$60, CX		// ETIMEDOUT
	CMPQ	CX, AX
	JEQ	darwin_etimedout
	MOVQ	$61, CX		// ECONNREFUSED
	CMPQ	CX, AX
	JEQ	darwin_econnrefused
	MOVQ	$62, CX		// ELOOP
	CMPQ	CX, AX
	JEQ	darwin_eloop
	MOVQ	$63, CX		// ENAMETOOLONG
	CMPQ	CX, AX
	JEQ	darwin_enametoolong
	MOVQ	$66, CX		// ENOTEMPTY
	CMPQ	CX, AX
	JEQ	darwin_enotempty
	MOVQ	$78, CX		// ENOSYS
	CMPQ	CX, AX
	JEQ	darwin_enosys
	RET

darwin_eperm:
	MOVL	$1, AX
	RET
darwin_enoent:
	MOVL	$2, AX
	RET
darwin_eintr:
	MOVL	$4, AX
	RET
darwin_eio:
	MOVL	$5, AX
	RET
darwin_ebadf:
	MOVL	$9, AX
	RET
darwin_enomem:
	MOVL	$12, AX
	RET
darwin_eacces:
	MOVL	$13, AX
	RET
darwin_efault:
	MOVL	$14, AX
	RET
darwin_eexist:
	MOVL	$17, AX
	RET
darwin_enotdir:
	MOVL	$20, AX
	RET
darwin_eisdir:
	MOVL	$21, AX
	RET
darwin_einval:
	MOVL	$22, AX
	RET
darwin_enfile:
	MOVL	$23, AX
	RET
darwin_emfile:
	MOVL	$24, AX
	RET
darwin_enospc:
	MOVL	$28, AX
	RET
darwin_erofs:
	MOVL	$30, AX
	RET
darwin_erange:
	MOVL	$34, AX
	RET
darwin_eagain:
	MOVL	$11, AX
	RET
darwin_einprogress:
	MOVL	$115, AX
	RET
darwin_ealready:
	MOVL	$114, AX
	RET
darwin_eprotonosupport:
	MOVL	$93, AX
	RET
darwin_eopnotsupp:
	MOVL	$95, AX
	RET
darwin_eaddrinuse:
	MOVL	$98, AX
	RET
darwin_eaddrnotavail:
	MOVL	$99, AX
	RET
darwin_econnaborted:
	MOVL	$103, AX
	RET
darwin_econnreset:
	MOVL	$104, AX
	RET
darwin_eisconn:
	MOVL	$106, AX
	RET
darwin_enotconn:
	MOVL	$107, AX
	RET
darwin_etimedout:
	MOVL	$110, AX
	RET
darwin_econnrefused:
	MOVL	$111, AX
	RET
darwin_eloop:
	MOVL	$40, AX
	RET
darwin_enametoolong:
	MOVL	$36, AX
	RET
darwin_enotempty:
	MOVL	$39, AX
	RET
darwin_enosys:
	MOVL	$38, AX
	RET

// func darwinHostCall2(fn, a1, a2 uintptr) uintptr
// Calls an arbitrary Darwin C ABI function pointer directly.
TEXT ·darwinHostCall2(SB),NOSPLIT,$0-32
	MOVQ	fn+0(FP), AX
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	// Go enters this ABI0 helper from multiple stack contexts. Align SP
	// dynamically before calling Darwin's SysV ABI so libSystem functions
	// can safely use aligned SSE stack stores.
	PUSHQ	R12
	MOVQ	SP, R12
	ANDQ	$~15, SP
	CALL	AX
	MOVQ	R12, SP
	POPQ	R12
	MOVQ	AX, ret+24(FP)
	RET

// func rawSyscall6Darwin(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
// Fast-path for the common syscalls whose Linux numbers differ from Darwin.
TEXT ·rawSyscall6Darwin(SB),NOSPLIT,$0-80
	MOVQ	trap+0(FP), BX
	CMPQ	BX, $SYS_READ_LINUX
	JEQ	darwin_read
	CMPQ	BX, $SYS_WRITE_LINUX
	JEQ	darwin_write
	CMPQ	BX, $SYS_CLOSE_LINUX
	JEQ	darwin_close
	CMPQ	BX, $SYS_OPENAT_LINUX
	JEQ	darwin_openat
	CMPQ	BX, $SYS_KILL_LINUX
	JEQ	darwin_kill
	JMP	darwin_enosys

darwin_read:
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	MOVQ	$SYS_READ_DARWIN, AX
	SYSCALL
	JMP	darwin_done

darwin_write:
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	MOVQ	$SYS_WRITE_DARWIN, AX
	SYSCALL
	JMP	darwin_done

darwin_close:
	MOVQ	a1+8(FP), DI
	MOVQ	$SYS_CLOSE_DARWIN, AX
	SYSCALL
	JMP	darwin_done

darwin_openat:
	MOVQ	a1+8(FP), DI
	CMPQ	DI, $AT_FDCWD
	JNE	darwin_openat_dirfd_ok
	MOVQ	$DARWIN_AT_FDCWD, DI
darwin_openat_dirfd_ok:
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	MOVQ	a4+32(FP), R10
	MOVQ	$SYS_OPENAT_DARWIN, AX
	SYSCALL
	JMP	darwin_done

darwin_kill:
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	$SYS_KILL_DARWIN, AX
	SYSCALL
	JMP	darwin_done

darwin_done:
	JCS	rawsyscall_darwin_err
	MOVQ	AX, r1+56(FP)
	MOVQ	DX, r2+64(FP)
	MOVQ	$0, err+72(FP)
	RET
rawsyscall_darwin_err:
	MOVQ	$-1, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	CALL	darwin_errno_to_cosmo<>(SB)
	MOVQ	AX, err+72(FP)
	RET

darwin_enosys:
	MOVQ	$-1, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	MOVQ	$38, err+72(FP)
	RET

// func rawSyscallNoError(trap uintptr, a1, a2, a3 uintptr) (r1, r2 uintptr)
// Darwin-aware: uses _cosmo_hostOS and _darwinTableAddr for translation.
TEXT ·rawSyscallNoError(SB),NOSPLIT,$0-48
	MOVQ	trap+0(FP), R8
	MOVL	·_cosmo_hostOS(SB), R10
	TESTL	$8, R10			// HOSTXNU
	JZ	rne_linux

	// Darwin: lookup translated syscall number from table.
	MOVQ	·_darwinTableAddr(SB), R11
	TESTQ	R11, R11
	JZ	rne_enosys
	MOVQ	R8, CX
	SHLQ	$2, CX
	ADDQ	CX, R11
	MOVL	(R11), AX
	TESTL	AX, AX
	JZ	rne_enosys
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	SYSCALL
	JCS	rne_darwin_err
	MOVQ	AX, r1+32(FP)
	MOVQ	DX, r2+40(FP)
	RET

rne_darwin_err:
	MOVQ	$-1, r1+32(FP)
	MOVQ	$0, r2+40(FP)
	RET

rne_enosys:
	MOVQ	$-1, r1+32(FP)
	MOVQ	$0, r2+40(FP)
	RET

rne_linux:
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	MOVQ	trap+0(FP), AX
	SYSCALL
	MOVQ	AX, r1+32(FP)
	MOVQ	DX, r2+40(FP)
	RET

// func rawVforkSyscall(trap, a1, a2, a3 uintptr) (r1 uintptr, err Errno)
// Not used by cosmo (uses pthread_create for process creation).
TEXT ·rawVforkSyscall(SB),NOSPLIT,$0-48
	MOVQ	$-1, r1+32(FP)
	MOVQ	$38, err+40(FP)		// ENOSYS
	RET
