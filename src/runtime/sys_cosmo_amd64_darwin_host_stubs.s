// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Darwin host stubs for amd64 runtime.
// These functions are defined here rather than in sys_cosmo_amd64.s because
// they require special handling or are only needed on Darwin.

//go:build cosmo && amd64

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_amd64.h"

#define DARWIN_ULOCK_WAIT        0x100001F
#define DARWIN_ULOCK_WAKE        0x1000020

// func ulock_wait(flags int32, addr *uint32, val uint32) int32
TEXT runtime·ulock_wait(SB),NOSPLIT|NOFRAME,$0-20
	MOVL	flags+0(FP), DI
	MOVQ	addr+8(FP), SI
	MOVL	val+16(FP), DX
	XORQ	R10, R10
	MOVL	$DARWIN_ULOCK_WAIT, AX
	SYSCALL
	RET

// func ulock_wake(flags int32, addr *uint32) int32
TEXT runtime·ulock_wake(SB),NOSPLIT|NOFRAME,$0-12
	MOVL	flags+0(FP), DI
	MOVQ	addr+8(FP), SI
	XORQ	DX, DX
	MOVL	$DARWIN_ULOCK_WAKE, AX
	SYSCALL
	RET

// Called by pthread_create with M* in DI.
TEXT runtime·darwinThreadEntry(SB),NOSPLIT|NOFRAME,$0
	MOVQ	DI, R12
	PUSH_REGS_HOST_TO_ABI0()
	MOVQ	m_g0(R12), R14
	CALL	runtime·save_g(SB)
	CALL	runtime·mstart(SB)
	POP_REGS_HOST_TO_ABI0()
	XORL	AX, AX
	RET
