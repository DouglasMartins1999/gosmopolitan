// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "textflag.h"

#define _HOSTLINUX 1
#define _HOSTXNU 8

TEXT _rt0_amd64_cosmo(SB),NOSPLIT,$-8
	// Save Syslib pointer from r15 (set by APE loader on Darwin)
	MOVQ	R15, runtime·libc___syslib(SB)
	// Direct Unix ELF exec doesn't come from the Darwin loader, so registers
	// like R15 may contain arbitrary values. Trust the explicit host-os value
	// first, then fall back to Darwin only when a Syslib pointer is present,
	// otherwise assume Linux for the Unix shell fallback path.
	TESTL	CX, CX
	JNZ	rcx_hostos
	TESTQ	R15, R15
	JZ	linux_hostos
	MOVL	$_HOSTXNU, runtime·libc___hostos(SB)
	JMP	_rt0_amd64(SB)
rcx_hostos:
	MOVL	CX, runtime·libc___hostos(SB)
	JMP	_rt0_amd64(SB)
linux_hostos:
	MOVL	$_HOSTLINUX, runtime·libc___hostos(SB)
	JMP	_rt0_amd64(SB)

TEXT _rt0_amd64_cosmo_lib(SB),NOSPLIT,$0
	JMP	_rt0_amd64_lib(SB)
