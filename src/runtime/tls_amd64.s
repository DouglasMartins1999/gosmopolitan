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

// load_g and save_g are called from ABI0 assembly at points where
// caller-save registers hold live values: gogo keeps its gobuf pointer in BX,
// morestack keeps m->g0 in BX, systemstack keeps m->curg in AX, and so on.
//
// On Linux and Darwin the assembler collapses "MOVQ TLS, r" into nothing and
// the g slot is addressed directly, so the scratch register is not actually
// clobbered. On Windows (and Android/Plan9) the TLS base has to be resolved
// through runtime.tls_g with an extra level of indirection, which really does
// use the scratch register. Use the callee-save R12 for that and preserve it,
// so these helpers are register-transparent on every target.
TEXT runtime·load_g(SB),NOSPLIT,$0
	PUSHQ	R12
#ifdef GOOS_cosmo
	MOVL	runtime·libc___hostos(SB), R12
	TESTL	$_HOSTXNU, R12
	JNZ	load_g_darwin
	TESTL	$_HOSTWINDOWS, R12
	JNZ	load_g_windows
	MOVQ	runtime·tls_g(SB), R12
	CMPQ	R12, $16
	JNE	load_g_windows
	MOVQ	TLS, R12
	MOVQ	0(R12)(TLS*1), R14
	JMP	load_g_done

load_g_darwin:
	MOVQ	0x30(GS), R14
	JMP	load_g_done

load_g_windows:
	MOVQ	runtime·tls_g(SB), R12
	MOVQ	0(R12)(GS*1), R14

load_g_done:
#else
	MOVQ	TLS, R12
	MOVQ	0(R12)(TLS*1), R14
#endif
	POPQ	R12
	RET

TEXT runtime·save_g(SB),NOSPLIT,$0
	PUSHQ	R12
#ifdef GOOS_cosmo
	MOVL	runtime·libc___hostos(SB), R12
	TESTL	$_HOSTXNU, R12
	JNZ	save_g_darwin
	TESTL	$_HOSTWINDOWS, R12
	JNZ	save_g_windows
	MOVQ	runtime·tls_g(SB), R12
	CMPQ	R12, $16
	JNE	save_g_windows
	MOVQ	TLS, R12
	MOVQ	R14, 0(R12)(TLS*1)
	JMP	save_g_done

save_g_darwin:
	MOVQ	R14, 0x30(GS)
	JMP	save_g_done

save_g_windows:
	MOVQ	runtime·tls_g(SB), R12
	MOVQ	R14, 0(R12)(GS*1)

save_g_done:
#else
	MOVQ	TLS, R12
	MOVQ	R14, 0(R12)(TLS*1)
#endif
	POPQ	R12
	RET
