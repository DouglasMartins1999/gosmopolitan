// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"

#ifdef GOOS_cosmo
// Host OS bit flags — must match runtime/cosmo_hostos.go and cosmo.HOSTXNU.
#define _HOSTXNU 8
#define _HOSTWINDOWS 4
#endif

TEXT runtime·load_g(SB),NOSPLIT,$0
#ifdef GOOS_cosmo
	// ABI wrappers may already hold arguments in caller-save registers.
	// Use a single callee-save scratch register while selecting host TLS.
	PUSHQ	R12
	MOVL	runtime·libc___hostos(SB), R12
	TESTL	$_HOSTXNU, R12
	JNZ	load_g_darwin
	TESTL	$_HOSTWINDOWS, R12
	JNZ	load_g_windows
	MOVQ	runtime·tls_g(SB), R12
	CMPQ	R12, $16
	JNE	load_g_windows
	JMP	load_g_tls

load_g_non_darwin:
#endif
#ifndef GOOS_darwin
#ifndef GOOS_plan9
#ifndef GOOS_windows
	MOVB	runtime·iscgo(SB), R11
	CMPB	R11, $0
	JEQ	nocgo
#endif
#endif
#endif
load_g_tls:
	MOVQ	TLS, R12
	MOVQ	0(R12)(TLS*1), R14

nocgo:
#ifdef GOOS_cosmo
	POPQ	R12
#endif
	RET

#ifdef GOOS_cosmo
load_g_darwin:
	MOVQ	0x30(GS), R14
	JMP	nocgo

load_g_windows:
	MOVQ	runtime·tls_g(SB), R12
	MOVQ	0(R12)(GS*1), R14
	JMP	nocgo
#endif

TEXT runtime·save_g(SB),NOSPLIT,$0
#ifdef GOOS_cosmo
	MOVL	runtime·libc___hostos(SB), R11
	TESTL	$_HOSTXNU, R11
	JNZ	save_g_darwin
	TESTL	$_HOSTWINDOWS, R11
	JNZ	save_g_windows
	MOVQ	runtime·tls_g(SB), CX
	CMPQ	CX, $16
	JNE	save_g_windows
	JMP	save_g_tls

save_g_non_darwin:
#endif
#ifndef GOOS_darwin
#ifndef GOOS_plan9
#ifndef GOOS_windows
	MOVB	runtime·iscgo(SB), R11
	CMPB	R11, $0
	JEQ	savenocgo
#endif
#endif
#endif
save_g_tls:
	MOVQ	TLS, BX
	MOVQ	R14, 0(BX)(TLS*1)

savenocgo:
	RET

#ifdef GOOS_cosmo
save_g_darwin:
	MOVQ	R14, 0x30(GS)
	RET

save_g_windows:
	MOVQ	runtime·tls_g(SB), CX
	MOVQ	R14, 0(CX)(GS*1)
	RET
#endif
