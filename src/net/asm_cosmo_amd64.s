// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "textflag.h"

// Assembly trampolines for calling Cosmopolitan C functions from Go.
// These are needed because Go's //go:linkname cannot directly call
// C functions with different ABIs. The trampolines handle the
// SysV calling convention (args in RDI, RSI, RDX, RCX, R8, R9).

// func cosmoGetifaddrs(ifap **cosmoIfaddrs) int32
TEXT ·cosmoGetifaddrs(SB), NOSPLIT, $0-12
	MOVQ ifap+0(FP), DI
	CALL getifaddrs(SB)
	MOVL AX, ret+8(FP)
	RET

// func cosmoFreeifaddrs(ifap *cosmoIfaddrs)
TEXT ·cosmoFreeifaddrs(SB), NOSPLIT, $0-8
	MOVQ ifap+0(FP), DI
	CALL freeifaddrs(SB)
	RET

// func cosmoIfNametoindex(name *byte) uint32
TEXT ·cosmoIfNametoindex(SB), NOSPLIT, $0-12
	MOVQ name+0(FP), DI
	CALL if_nametoindex(SB)
	MOVL AX, ret+8(FP)
	RET

// func cosmoIoctl(fd int32, request uint64, arg unsafe.Pointer) int32
// Note: ioctl is variadic in C. On x86-64 SysV ABI, %al must be 0
// to indicate no vector registers are used for variadic args.
TEXT ·cosmoIoctl(SB), NOSPLIT, $0-28
	MOVL fd+0(FP), DI
	MOVQ request+8(FP), SI
	MOVQ arg+16(FP), DX
	XORL AX, AX        // 0 vector registers for variadic
	CALL ioctl(SB)
	MOVL AX, ret+24(FP)
	RET
