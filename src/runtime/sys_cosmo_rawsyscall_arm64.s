// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

// Minimal raw syscall stubs for arm64.
// These provide ONLY the SVC instruction + error handling.
// All logic (OS detection, syscall numbers, argument marshaling)
// lives in Go (sys_cosmo_shared.go).

#include "textflag.h"

// rawSyscall executes a Linux syscall on arm64.
// trap is the Linux syscall number, already in R8.
// a1-a3 are the arguments, already in R0/R1/R2.
// Returns r1, r2, err via stack (ABI0).
//
// func rawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err uintptr)
TEXT ·rawSyscall(SB),NOSPLIT|NOFRAME,$0-40
	MOVD	trap+0(FP), R8
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	SVC	$0
	CMP	$-4095, R0
	BCC	rawsyscall_ok
	NEG	R0, R0
	MOVD	R0, err+40(FP)
	MOVD	$-1, R0
	MOVD	R0, r1+32(FP)
	MOVD	$0, R0
	MOVD	R0, r2+36(FP)
	RET
rawsyscall_ok:
	MOVD	R0, r1+32(FP)
	MOVD	R1, r2+36(FP)
	MOVD	$0, R0
	MOVD	R0, err+40(FP)
	RET

// rawSyscallDarwin executes a Darwin syscall on arm64.
// trap is the Darwin syscall number (no prefix needed).
//
// func rawSyscallDarwin(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err uintptr)
TEXT ·rawSyscallDarwin(SB),NOSPLIT|NOFRAME,$0-40
	MOVD	trap+0(FP), R16
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	SVC	$0x80
	BCS	rawsyscall_darwin_err
	MOVD	R0, r1+32(FP)
	MOVD	R1, r2+36(FP)
	MOVD	$0, R0
	MOVD	R0, err+40(FP)
	RET
rawsyscall_darwin_err:
	NEG	R0, R0
	MOVD	R0, err+40(FP)
	MOVD	$-1, R0
	MOVD	R0, r1+32(FP)
	MOVD	$0, R0
	MOVD	R0, r2+36(FP)
	RET
