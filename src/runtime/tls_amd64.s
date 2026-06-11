// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"

// Host OS bit flags — must match runtime/cosmo_hostos.go and cosmo.HOSTXNU.
#define _HOSTXNU 8

// load_g loads g from TLS. On Darwin host, it reads the pthread base from
// %gs:0 and then indexes it with runtime.tls_g_darwin, mirroring the arm64
// cosmo path that uses a discovered Darwin TLS slot. On other hosts, it uses
// the standard %fs-based TLS access.
TEXT runtime·load_g(SB),NOSPLIT,$0
	MOVL	runtime·libc___hostos(SB), AX
	CMPL	AX, $_HOSTXNU
	JEQ	load_g_darwin

	// Non-Darwin host: use standard TLS access
	MOVQ	TLS, BX
	MOVQ	0(BX)(TLS*1), R14
	RET

load_g_darwin:
	CALL	runtime·readTLSBase(SB)
	MOVQ	runtime·tls_g_darwin(SB), CX
	MOVQ	(AX)(CX*1), R14
	RET

// save_g saves g to TLS. On Darwin host, it writes into the discovered TLS
// slot off the pthread base returned by %gs:0. On other hosts, it uses the
// standard %fs-based TLS access.
TEXT runtime·save_g(SB),NOSPLIT,$0
	MOVL	runtime·libc___hostos(SB), AX
	CMPL	AX, $_HOSTXNU
	JEQ	save_g_darwin

	// Non-Darwin host: use standard TLS access
	MOVQ	TLS, BX
	MOVQ	R14, 0(BX)(TLS*1)
	RET

save_g_darwin:
	CALL	runtime·readTLSBase(SB)
	MOVQ	runtime·tls_g_darwin(SB), CX
	MOVQ	R14, (AX)(CX*1)
	RET

// tls_g_darwin is the discovered offset of g within Darwin's pthread TLS block.
DATA runtime·tls_g_darwin+0(SB)/8, $0
GLOBL runtime·tls_g_darwin(SB), NOPTR, $8
