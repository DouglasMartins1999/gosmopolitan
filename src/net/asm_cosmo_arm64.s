// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

#include "textflag.h"

// Assembly trampolines for calling Cosmopolitan C functions from Go.
// On ARM64 AAPCS64, arguments go in X0, X1, X2, X3, etc.
// Return value is in X0. Use BL for function calls.

// func cosmoGetifaddrs(ifap **cosmoIfaddrs) int32
TEXT ·cosmoGetifaddrs(SB), NOSPLIT, $0-12
	MOVD ifap+0(FP), R0
	BL   getifaddrs(SB)
	MOVW R0, ret+8(FP)
	RET

// func cosmoFreeifaddrs(ifap *cosmoIfaddrs)
TEXT ·cosmoFreeifaddrs(SB), NOSPLIT, $0-8
	MOVD ifap+0(FP), R0
	BL   freeifaddrs(SB)
	RET

// func cosmoIfNametoindex(name *byte) uint32
TEXT ·cosmoIfNametoindex(SB), NOSPLIT, $0-12
	MOVD name+0(FP), R0
	BL   if_nametoindex(SB)
	MOVW R0, ret+8(FP)
	RET

// func cosmoIoctl(fd int32, request uint64, arg unsafe.Pointer) int32
// Note: On ARM64, there is no special variadic handling needed
// (unlike x86-64 SysV which requires %al=0).
TEXT ·cosmoIoctl(SB), NOSPLIT, $0-28
	MOVW fd+0(FP), R0
	MOVD request+8(FP), R1
	MOVD arg+16(FP), R2
	BL   ioctl(SB)
	MOVW R0, ret+24(FP)
	RET
