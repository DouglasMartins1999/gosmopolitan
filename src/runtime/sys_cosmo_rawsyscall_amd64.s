// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

// Minimal raw syscall stubs for amd64.
// These provide ONLY the SYSCALL instruction + error handling.
// All logic (OS detection, syscall numbers, argument marshaling)
// lives in Go (sys_cosmo_shared.go).

#include "textflag.h"

// rawSyscall executes a Linux syscall on amd64.
// trap is the Linux syscall number, already in AX.
// a1-a3 are the arguments, already in DI/SI/DX.
// Returns r1, r2, err via stack (ABI0).
//
// func rawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err uintptr)
TEXT ·rawSyscall(SB),NOSPLIT|NOFRAME,$0-40
	MOVQ	trap+0(FP), AX
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	SYSCALL
	JCS	rawsyscall_err
	MOVQ	AX, r1+32(FP)
	MOVQ	DX, r2+36(FP)
	MOVQ	$0, err+40(FP)
	RET
rawsyscall_err:
	NEGQ	AX
	MOVQ	AX, err+40(FP)
	MOVQ	$-1, r1+32(FP)
	MOVQ	$0, r2+36(FP)
	RET

// rawSyscallDarwin executes a Darwin syscall on amd64.
// trap is the Darwin syscall number (0x2000000 | nr).
//
// func rawSyscallDarwin(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err uintptr)
TEXT ·rawSyscallDarwin(SB),NOSPLIT|NOFRAME,$0-40
	MOVQ	trap+0(FP), AX
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	SYSCALL
	JCS	rawsyscall_darwin_err
	MOVQ	AX, r1+32(FP)
	MOVQ	DX, r2+36(FP)
	MOVQ	$0, err+40(FP)
	RET
rawsyscall_darwin_err:
	NEGQ	AX
	MOVQ	AX, err+40(FP)
	MOVQ	$-1, r1+32(FP)
	MOVQ	$0, r2+36(FP)
	RET
