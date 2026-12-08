// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "go_tls.h"
#include "funcdata.h"
#include "textflag.h"
#include "tls_arm64.h"

#ifdef GOOS_cosmo
#define MRS_TPIDR_EL0_R0 WORD $0xd53bd040
#define MRS_TPIDRRO_EL0_R0 WORD $0xd53bd060
// Host OS bit flags — must match runtime/cosmo_hostos.go and cosmo.HOSTXNU.
#define _HOSTXNU 8
#endif

TEXT runtime·load_g(SB),NOSPLIT,$0
#ifdef GOOS_cosmo
	// The host-OS check below needs R1, and the TLS read needs R0.  Both are
	// argument registers for callers (notably asmcgocall, which keeps the
	// callee address in R1), so save and restore them: load_g is supposed to
	// be transparent to everything except g (R28).
	MOVD	R0, R12
	MOVD	R1, R13
	MOVW	runtime·libc___hostos(SB), R1
	ANDS	$_HOSTXNU, R1, ZR
	BEQ	load_g_non_darwin

	MRS_TPIDRRO_EL0_R0
	AND	$0xfffffffffffffff8, R0
	MOVD	runtime·tls_g_darwin(SB), R27
	MOVD	(R0)(R27), g
	MOVD	R12, R0
	MOVD	R13, R1
	RET

load_g_non_darwin:
	MOVD	R12, R0
	MOVD	R13, R1
#endif
#ifndef GOOS_darwin
#ifndef GOOS_openbsd
#ifndef GOOS_windows
	MOVB	runtime·iscgo(SB), R0
	CBZ	R0, nocgo
#endif
#endif
#endif

	MRS_TPIDR_R0
#ifdef TLS_darwin
	// Darwin sometimes returns unaligned pointers
	AND	$0xfffffffffffffff8, R0
#endif
	MOVD	runtime·tls_g(SB), R27
	MOVD	(R0)(R27), g

nocgo:
	RET

TEXT runtime·save_g(SB),NOSPLIT,$0
#ifdef GOOS_cosmo
	MOVD	R0, R12
	MOVD	R1, R13
	MOVW	runtime·libc___hostos(SB), R1
	ANDS	$_HOSTXNU, R1, ZR
	BEQ	save_g_non_darwin

	MRS_TPIDRRO_EL0_R0
	AND	$0xfffffffffffffff8, R0
	MOVD	runtime·tls_g_darwin(SB), R27
	MOVD	g, (R0)(R27)
	MOVD	R12, R0
	MOVD	R13, R1
	RET

save_g_non_darwin:
	MOVD	R12, R0
	MOVD	R13, R1
#endif
#ifndef GOOS_darwin
#ifndef GOOS_openbsd
#ifndef GOOS_windows
	MOVB	runtime·iscgo(SB), R0
	CBZ	R0, nocgo
#endif
#endif
#endif

	MRS_TPIDR_R0
#ifdef TLS_darwin
	// Darwin sometimes returns unaligned pointers
	AND	$0xfffffffffffffff8, R0
#endif
	MOVD	runtime·tls_g(SB), R27
	MOVD	g, (R0)(R27)

nocgo:
	RET

#ifdef TLSG_IS_VARIABLE
#ifdef GOOS_android
// Use the free TLS_SLOT_APP slot #2 on Android Q.
// Earlier androids are set up in gcc_android.c.
DATA runtime·tls_g+0(SB)/8, $16
#endif
GLOBL runtime·tls_g+0(SB), NOPTR, $8
#else
GLOBL runtime·tls_g+0(SB), TLSBSS, $8
#endif

#ifdef GOOS_cosmo
DATA runtime·tls_g_darwin+0(SB)/8, $0
GLOBL runtime·tls_g_darwin+0(SB), NOPTR, $8
#endif
