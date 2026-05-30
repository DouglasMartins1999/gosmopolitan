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
