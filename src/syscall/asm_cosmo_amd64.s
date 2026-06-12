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
#define SYS_DARWIN_STAT    338
#define SYS_DARWIN_FSTAT   339
#define SYS_DARWIN_LSTAT   340
#define SYS_DARWIN_FSTATAT 470

// func darwinFstatat(dirfd int, path *byte, buf *byte, flags int) int32
// Returns 0 on success, errno on error.
TEXT ·darwinFstatat(SB),NOSPLIT,$0-36
	MOVL	dirfd+0(FP), DI
	MOVQ	path+8(FP), SI
	MOVQ	buf+16(FP), DX
	MOVL	flags+24(FP), R10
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
	MOVL	fd+0(FP), DI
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
	// Fallback: return AX unchanged.
	RET

darwin_eperm:
	MOVL	$1, AX
	RET
darwin_enoent:
	MOVL	$2, AX
	RET

// func darwinHostCall2(fn, a1, a2 uintptr) uintptr
// Calls an arbitrary Darwin C ABI function pointer directly.
TEXT ·darwinHostCall2(SB),NOSPLIT,$0-32
	MOVQ	fn+0(FP), BX
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	CALL	(BX)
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
	MOVL	$0, err+72(FP)
	RET
rawsyscall_darwin_err:
	MOVQ	$-1, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	CALL	darwin_errno_to_cosmo<>(SB)
	MOVL	AX, err+72(FP)
	RET

darwin_enosys:
	MOVQ	$-1, r1+56(FP)
	MOVQ	$0, r2+64(FP)
	MOVL	$38, err+72(FP)
	RET
