// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"

// Host OS bit flags — must match runtime/cosmo_hostos.go and cosmo.HOSTXNU.
#define _HOSTXNU 8

// load_g loads g from TLS. On Darwin host, reads g from the pthread TLS block
// at a fixed offset. On other hosts, uses the standard %fs-based TLS access.
//
//go:nosplit
TEXT runtime·load_g(SB),NOSPLIT,$0
	MOVL	runtime·libc___hostos(SB), R11
	CMPL	R11, $_HOSTXNU
	JEQ	load_g_darwin

	// Non-Darwin host: use standard TLS access
	MOVQ	TLS, BX
	MOVQ	0(BX)(TLS*1), R14
	RET

load_g_darwin:
	MOVQ	0x30(GS), R14
	RET

// save_g saves g to TLS. On Darwin host, writes g to the pthread TLS block.
// On other hosts, uses the standard %fs-based TLS access.
//
//go:nosplit
TEXT runtime·save_g(SB),NOSPLIT,$0
	MOVL	runtime·libc___hostos(SB), R11
	CMPL	R11, $_HOSTXNU
	JEQ	save_g_darwin

	// Non-Darwin host: use standard TLS access
	MOVQ	TLS, BX
	MOVQ	R14, 0(BX)(TLS*1)
	RET

save_g_darwin:
	MOVQ	R14, 0x30(GS)
	RET
