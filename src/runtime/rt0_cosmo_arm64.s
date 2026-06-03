// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

#include "textflag.h"

TEXT _rt0_arm64_cosmo(SB),NOSPLIT|NOFRAME,$0
	// Save host OS from x3 (set by APE loader).
	// We write into a dedicated assembly-allocated variable instead of
	// libc___hostos because the Go linker has a bug on arm64 where
	// R_ARM64_PCREL_LDST relocations for Go-declared variables resolve
	// to the wrong page offset when accessed from assembly. Using an
	// assembly-allocated variable and absolute addressing avoids this.
	MOVD	$runtime·cosmoHostOSValue(SB), R26
	MOVW	R3, (R26)
	// Verify R3 was actually 8. If not, hang.
	CMP	$8, R3
	BNE	rt0_hang
	// Save Syslib pointer from x15 for Darwin-host shims that need loader services.
	// Use an assembly-allocated variable to avoid the Go linker PCREL bug.
	MOVD	$runtime·cosmoSyslibPtr(SB), R26
	MOVD	R15, (R26)
	MOVD	0(RSP), R0	// argc
	ADD	$8, RSP, R1	// argv
	JMP	runtime·rt0_go_cosmo_probe(SB)

rt0_hang:
	B	rt0_hang

TEXT _rt0_arm64_cosmo_lib(SB),NOSPLIT,$0
	B	_rt0_arm64_lib(SB)

TEXT runtime·rt0_go_cosmo_probe(SB),NOSPLIT|NOFRAME,$0
	JMP	runtime·rt0_go_body(SB)

// cosmoHostOSValue stores the host OS indicator written by the APE loader.
// Declared here in assembly to avoid a Go linker bug on arm64 where
// PCREL relocations for Go-declared variables resolve to wrong offsets.
DATA runtime·cosmoHostOSValue+0(SB)/4, $0
GLOBL runtime·cosmoHostOSValue(SB), NOPTR, $4

// cosmoSyslibPtr stores the Syslib pointer passed by the APE loader in x15.
// Declared here in assembly for the same reason as cosmoHostOSValue.
DATA runtime·cosmoSyslibPtr+0(SB)/8, $0
GLOBL runtime·cosmoSyslibPtr(SB), NOPTR, $8

// func CosmoSyslib() uintptr
// Returns the Syslib pointer saved by the APE loader entry point.
TEXT runtime·CosmoSyslib(SB),NOSPLIT|NOFRAME,$0
	MOVD	$runtime·cosmoSyslibPtr(SB), R26
	MOVD	(R26), R0
	RET
