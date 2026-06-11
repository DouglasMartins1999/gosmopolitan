// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "textflag.h"

#define _HOSTXNU 8

TEXT _rt0_amd64_cosmo(SB),NOSPLIT,$-8
	// Save Syslib pointer from r15 (set by APE loader on Darwin)
	MOVQ	R15, runtime·libc___syslib(SB)
	// On Darwin-host APE launches, R15 holds the loader Syslib pointer.
	// Prefer that signal over RCX so the runtime doesn't fall back to the
	// generic %fs-based TLS probe if the transient host-os register was lost.
	TESTQ	R15, R15
	JZ	1(PC)
	MOVL	$_HOSTXNU, runtime·libc___hostos(SB)
	JMP	2(PC)
	// Save host OS from rcx (set by APE loader's Launch function)
	MOVL	CX, runtime·libc___hostos(SB)
	JMP	_rt0_amd64(SB)

TEXT _rt0_amd64_cosmo_lib(SB),NOSPLIT,$0
	JMP	_rt0_amd64_lib(SB)
