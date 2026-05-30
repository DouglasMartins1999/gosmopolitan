// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

#include "textflag.h"

TEXT _rt0_arm64_cosmo(SB),NOSPLIT|NOFRAME,$0
	// Debug on Darwin host: prove the loader reached the cosmo rt0 shim.
	CMP	$8, R3
	BNE	rt0_cosmo_after_debug0
	MOVD	R0, R20
	MOVD	R1, R21
	MOVD	R3, R22
	MOVD	R15, R23
	MOVD	$2, R0
	MOVD	$rt0_cosmo_msg0<>(SB), R1
	MOVD	$2, R2
	MOVD	$4, R16
	WORD	$0xd4001001
	MOVD	R20, R0
	MOVD	R21, R1
	MOVD	R22, R3
	MOVD	R23, R15
rt0_cosmo_after_debug0:
	// Save host OS from x3 (set by APE loader)
	MOVW	R3, runtime·libc___hostos(SB)
	// Save Syslib pointer from x15 for Darwin-host shims that need loader services.
	MOVD	R15, runtime·libc___syslib(SB)
	// Debug on Darwin host: prove hostos/syslib were persisted before main.
	CMP	$8, R3
	BNE	rt0_cosmo_after_debug1
	MOVD	R0, R20
	MOVD	R1, R21
	MOVD	R15, R23
	MOVD	$2, R0
	MOVD	$rt0_cosmo_msg1<>(SB), R1
	MOVD	$2, R2
	MOVD	$4, R16
	WORD	$0xd4001001
	MOVD	R20, R0
	MOVD	R21, R1
	MOVD	R23, R15
rt0_cosmo_after_debug1:
	MOVD	0(RSP), R0	// argc
	ADD	$8, RSP, R1	// argv
	JMP	runtime·rt0_go_cosmo_probe(SB)

TEXT _rt0_arm64_cosmo_lib(SB),NOSPLIT,$0
	B	_rt0_arm64_lib(SB)

TEXT runtime·rt0_go_cosmo_probe(SB),NOSPLIT|NOFRAME,$0
	CMP	$8, R3
	BNE	rt0_cosmo_probe_after
	MOVD	R0, R20
	MOVD	R1, R21
	MOVD	$2, R0
	MOVD	$rt0_cosmo_msg2<>(SB), R1
	MOVD	$2, R2
	MOVD	$4, R16
	WORD	$0xd4001001
	MOVD	R20, R0
	MOVD	R21, R1
rt0_cosmo_probe_after:
	JMP	runtime·rt0_go_body(SB)

DATA rt0_cosmo_msg0<>+0(SB)/4, $"0\n\x00"
GLOBL rt0_cosmo_msg0<>(SB), RODATA, $4
DATA rt0_cosmo_msg1<>+0(SB)/4, $"1\n\x00"
GLOBL rt0_cosmo_msg1<>(SB), RODATA, $4
DATA rt0_cosmo_msg2<>+0(SB)/4, $"2\n\x00"
GLOBL rt0_cosmo_msg2<>(SB), RODATA, $4
