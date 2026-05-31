// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

#include "textflag.h"

#define SYS_READ_LINUX 63
#define SYS_WRITE_LINUX 64
#define SYS_CLOSE_LINUX 57
#define SYS_OPENAT_LINUX 56
#define AT_FDCWD -100

#define SYS_READ_DARWIN 3
#define SYS_WRITE_DARWIN 4
#define SYS_OPEN_DARWIN 5
#define SYS_CLOSE_DARWIN 6

// func rawSyscall6Darwin(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
// Fast-path for the 4 most common syscalls. Called from RawSyscall6 when hostOS=XNU.
TEXT ·rawSyscall6Darwin(SB),NOSPLIT,$0-80
	MOVD	trap+0(FP), R8
	CMP	$SYS_READ_LINUX, R8
	BEQ	darwin_read
	CMP	$SYS_WRITE_LINUX, R8
	BEQ	darwin_write
	CMP	$SYS_CLOSE_LINUX, R8
	BEQ	darwin_close
	CMP	$SYS_OPENAT_LINUX, R8
	BEQ	darwin_openat
	B	darwin_enosys

darwin_read:
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	$SYS_READ_DARWIN, R16
	WORD	$0xd4001001
	B	darwin_done

darwin_write:
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	$SYS_WRITE_DARWIN, R16
	WORD	$0xd4001001
	B	darwin_done

darwin_close:
	MOVD	a1+8(FP), R0
	MOVD	$SYS_CLOSE_DARWIN, R16
	WORD	$0xd4001001
	B	darwin_done

darwin_openat:
	MOVD	a1+8(FP), R9
	CMP	$AT_FDCWD, R9
	BNE	darwin_enosys
	MOVD	a2+16(FP), R0
	MOVD	a3+24(FP), R1
	MOVD	a4+32(FP), R2
	MOVD	$SYS_OPEN_DARWIN, R16
	WORD	$0xd4001001
	B	darwin_done

darwin_done:
	BCS	darwin_err
	MOVD	R0, r1+56(FP)
	MOVD	R1, r2+64(FP)
	MOVD	ZR, err+72(FP)
	RET

darwin_err:
	MOVD	$-1, R4
	MOVD	R4, r1+56(FP)
	MOVD	ZR, r2+64(FP)
	MOVD	R0, err+72(FP)
	RET

darwin_enosys:
	MOVD	$-1, R4
	MOVD	R4, r1+56(FP)
	MOVD	ZR, r2+64(FP)
	MOVD	$78, R0
	MOVD	R0, err+72(FP)
	RET

// func rawSyscallNoError(trap uintptr, a1, a2, a3 uintptr) (r1, r2 uintptr)
// Darwin-aware: uses _cosmo_hostOS and _darwinTableAddr for translation.
TEXT ·rawSyscallNoError(SB),NOSPLIT,$0-48
	MOVD	trap+0(FP), R8
	MOVW	·_cosmo_hostOS(SB), R10
	CMP	$8, R10			// HOSTXNU
	BNE	rne_linux

	// Darwin: lookup translated syscall number from table
	MOVD	·_darwinTableAddr(SB), R11
	CBZ	R11, rne_enosys
	ADD	R8<<2, R11, R11
	MOVW	(R11), R16
	CBZ	R16, rne_enosys
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	WORD	$0xd4001001
	BCS	rne_darwin_err
	MOVD	R0, r1+32(FP)
	MOVD	R1, r2+40(FP)
	RET

rne_darwin_err:
	MOVD	$-1, R0
	MOVD	R0, r1+32(FP)
	MOVD	ZR, r2+40(FP)
	RET

rne_enosys:
	MOVD	$-1, R0
	MOVD	R0, r1+32(FP)
	MOVD	ZR, r2+40(FP)
	RET

rne_linux:
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	$0, R3
	MOVD	$0, R4
	MOVD	$0, R5
	SVC
	MOVD	R0, r1+32(FP)
	MOVD	R1, r2+40(FP)
	RET

// func rawVforkSyscall(trap, a1, a2, a3 uintptr) (r1, err uintptr)
// Not used by cosmo (uses pthread_create for process creation).
TEXT ·rawVforkSyscall(SB),NOSPLIT,$0-48
	MOVD	$-1, R0
	MOVD	R0, r1+32(FP)
	MOVD	$38, R0		// ENOSYS
	MOVD	R0, err+40(FP)
	RET

// Darwin stat syscall numbers (direct, not through translation table).
#define SYS_DARWIN_FSTATAT 337
#define SYS_DARWIN_STAT    338
#define SYS_DARWIN_FSTAT   339
#define SYS_DARWIN_LSTAT   340

// func darwinFstatat(dirfd int, path *byte, buf *byte, flags int) int32
// Returns 0 on success, errno on error.
TEXT ·darwinFstatat(SB),NOSPLIT,$0-36
	MOVW	dirfd+0(FP), R0
	MOVD	path+8(FP), R1
	MOVD	buf+16(FP), R2
	MOVW	flags+24(FP), R3
	MOVD	$SYS_DARWIN_FSTATAT, R16
	WORD	$0xd4001001
	BCS	darwin_fstatat_err
	MOVW	$0, ret+32(FP)
	RET
darwin_fstatat_err:
	MOVW	R0, ret+32(FP)
	RET

// func darwinStat(path *byte, buf *byte) int32
TEXT ·darwinStat(SB),NOSPLIT,$0-20
	MOVD	path+0(FP), R0
	MOVD	buf+8(FP), R1
	MOVD	$SYS_DARWIN_STAT, R16
	WORD	$0xd4001001
	BCS	darwin_stat_err
	MOVW	$0, ret+16(FP)
	RET
darwin_stat_err:
	MOVW	R0, ret+16(FP)
	RET

// func darwinFstat(fd int, buf *byte) int32
TEXT ·darwinFstat(SB),NOSPLIT,$0-20
	MOVW	fd+0(FP), R0
	MOVD	buf+8(FP), R1
	MOVD	$SYS_DARWIN_FSTAT, R16
	WORD	$0xd4001001
	BCS	darwin_fstat_err
	MOVW	$0, ret+16(FP)
	RET
darwin_fstat_err:
	MOVW	R0, ret+16(FP)
	RET

// func darwinLstat(path *byte, buf *byte) int32
TEXT ·darwinLstat(SB),NOSPLIT,$0-20
	MOVD	path+0(FP), R0
	MOVD	buf+8(FP), R1
	MOVD	$SYS_DARWIN_LSTAT, R16
	WORD	$0xd4001001
	BCS	darwin_lstat_err
	MOVW	$0, ret+16(FP)
	RET
darwin_lstat_err:
	MOVW	R0, ret+16(FP)
	RET
