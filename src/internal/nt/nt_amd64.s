// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "textflag.h"

// Host OS bitmask values from Cosmopolitan libc/dce.h.
#define _HOSTWINDOWS 4

// loadlibrary, freelibrary, getprocaddress call Cosmopolitan's own
// wrappers (libc_LoadLibraryA, etc.) which already handle SysV↔Windows
// ABI translation internally. No runtime dispatch needed.

// func loadlibrary(name unsafe.Pointer) (uintptr, uintptr, uintptr)
TEXT ·loadlibrary(SB), NOSPLIT, $0-24
	MOVQ name+0(FP), DI
	CALL libc_LoadLibraryA(SB)
	MOVQ AX, ret+8(FP)
	MOVQ $0, ret+16(FP)
	MOVQ $0, ret+24(FP)
	RET

// func freelibrary(h uintptr) (uintptr, uintptr, uintptr)
TEXT ·freelibrary(SB), NOSPLIT, $0-24
	MOVQ h+0(FP), DI
	CALL libc_FreeLibrary(SB)
	MOVQ AX, ret+8(FP)
	MOVQ $0, ret+16(FP)
	MOVQ $0, ret+24(FP)
	RET

// func getprocaddress(h uintptr, name unsafe.Pointer) (uintptr, uintptr, uintptr)
TEXT ·getprocaddress(SB), NOSPLIT, $0-32
	MOVQ h+0(FP), DI
	MOVQ name+8(FP), SI
	CALL libc_GetProcAddress(SB)
	MOVQ AX, ret+16(FP)
	MOVQ $0, ret+24(FP)
	MOVQ $0, ret+32(FP)
	RET

// func getLastError() uint32
// Returns the last Windows error code via GetLastError.
// On non-Windows hosts, returns 0.
TEXT ·getLastError(SB), NOSPLIT, $0-8
	MOVL libc___hostos(SB), R13
	TESTL $_HOSTWINDOWS, R13
	JNZ  glew
	// Non-Windows: return 0
	MOVL $0, ret+0(FP)
	RET
glew:
	// Windows: call GetLastError (no args, returns DWORD in EAX)
	CALL libc_GetLastError(SB)
	MOVL AX, ret+0(FP)
	RET

// syscalln0–syscalln6 call raw function pointers from GetProcAddress.
// On Windows these are real Windows API functions expecting Windows x64
// calling convention (RCX, RDX, R8, R9 + 32-byte shadow space).
// On non-Windows hosts they use SysV (RDI, RSI, RDX, RCX, R8, R9).
// We check __hostos at runtime to select the correct convention.

// func syscalln0(trap uintptr) (uintptr, uintptr, uintptr)
TEXT ·syscalln0(SB), NOSPLIT, $0-24
	MOVQ trap+0(FP), AX
	MOVL libc___hostos(SB), R13
	TESTL $_HOSTWINDOWS, R13
	JNZ  s0w
	CALL AX
	JMP  s0done
s0w:
	SUBQ $32, SP
	CALL AX
	ADDQ $32, SP
s0done:
	MOVQ AX, ret+8(FP)
	MOVQ $0, ret+16(FP)
	MOVQ $0, ret+24(FP)
	RET

// func syscalln1(trap, a1 uintptr) (uintptr, uintptr, uintptr)
TEXT ·syscalln1(SB), NOSPLIT, $0-32
	MOVQ trap+0(FP), AX
	MOVQ a1+8(FP), R12
	MOVL libc___hostos(SB), R13
	TESTL $_HOSTWINDOWS, R13
	JNZ  s1w
	MOVQ R12, DI
	CALL AX
	JMP  s1done
s1w:
	MOVQ R12, CX
	SUBQ $32, SP
	CALL AX
	ADDQ $32, SP
s1done:
	MOVQ AX, ret+16(FP)
	MOVQ $0, ret+24(FP)
	MOVQ $0, ret+32(FP)
	RET

// func syscalln2(trap, a1, a2 uintptr) (uintptr, uintptr, uintptr)
TEXT ·syscalln2(SB), NOSPLIT, $0-40
	MOVQ trap+0(FP), AX
	MOVQ a1+8(FP), R12
	MOVQ a2+16(FP), R11
	MOVL libc___hostos(SB), R13
	TESTL $_HOSTWINDOWS, R13
	JNZ  s2w
	MOVQ R12, DI
	MOVQ R11, SI
	CALL AX
	JMP  s2done
s2w:
	MOVQ R12, CX
	MOVQ R11, DX
	SUBQ $32, SP
	CALL AX
	ADDQ $32, SP
s2done:
	MOVQ AX, ret+24(FP)
	MOVQ $0, ret+32(FP)
	MOVQ $0, ret+40(FP)
	RET

// func syscalln3(trap, a1, a2, a3 uintptr) (uintptr, uintptr, uintptr)
TEXT ·syscalln3(SB), NOSPLIT, $0-48
	MOVQ trap+0(FP), AX
	MOVQ a1+8(FP), R12
	MOVQ a2+16(FP), R11
	MOVQ a3+24(FP), R10
	MOVL libc___hostos(SB), R13
	TESTL $_HOSTWINDOWS, R13
	JNZ  s3w
	MOVQ R12, DI
	MOVQ R11, SI
	MOVQ R10, DX
	CALL AX
	JMP  s3done
s3w:
	MOVQ R12, CX
	MOVQ R11, DX
	MOVQ R10, R8
	SUBQ $32, SP
	CALL AX
	ADDQ $32, SP
s3done:
	MOVQ AX, ret+32(FP)
	MOVQ $0, ret+40(FP)
	MOVQ $0, ret+48(FP)
	RET

// func syscalln4(trap, a1, a2, a3, a4 uintptr) (uintptr, uintptr, uintptr)
TEXT ·syscalln4(SB), NOSPLIT, $0-56
	MOVQ trap+0(FP), AX
	MOVQ a1+8(FP), R12
	MOVQ a2+16(FP), R11
	MOVQ a3+24(FP), R10
	MOVQ a4+32(FP), R9
	MOVL libc___hostos(SB), R13
	TESTL $_HOSTWINDOWS, R13
	JNZ  s4w
	MOVQ R12, DI
	MOVQ R11, SI
	MOVQ R10, DX
	MOVQ R9, CX
	CALL AX
	JMP  s4done
s4w:
	// Windows: arg1=RCX, arg2=RDX, arg3=R8, arg4=R9
	// Save arg4 (R9) before we clobber it
	PUSHQ R9
	MOVQ R12, CX
	MOVQ R11, DX
	MOVQ R10, R8
	POPQ R9
	SUBQ $32, SP
	CALL AX
	ADDQ $32, SP
s4done:
	MOVQ AX, ret+40(FP)
	MOVQ $0, ret+48(FP)
	MOVQ $0, ret+56(FP)
	RET

// func syscalln5(trap, a1, a2, a3, a4, a5 uintptr) (uintptr, uintptr, uintptr)
TEXT ·syscalln5(SB), NOSPLIT, $0-64
	MOVQ trap+0(FP), AX
	MOVQ a1+8(FP), R12
	MOVQ a2+16(FP), R11
	MOVQ a3+24(FP), R10
	MOVQ a4+32(FP), R9
	MOVQ a5+40(FP), R8
	MOVL libc___hostos(SB), R13
	TESTL $_HOSTWINDOWS, R13
	JNZ  s5w
	// SysV: RDI, RSI, RDX, RCX, R8, R9
	MOVQ R12, DI
	MOVQ R11, SI
	MOVQ R10, DX
	MOVQ R9, CX
	// R8 already has arg5
	CALL AX
	JMP  s5done
s5w:
	// Windows: arg1=RCX, arg2=RDX, arg3=R8, arg4=R9, arg5=[SP+32]
	// Save all args to stack first, then rearrange
	PUSHQ R8  // save arg5 (was in R8)
	PUSHQ R9  // save arg4 (was in R9)
	MOVQ R12, CX     // arg1
	MOVQ R11, DX     // arg2
	POPQ R9          // arg4 → R9
	POPQ R8          // arg3 ← was arg5 in R8, but we need arg3 in R8
	// Wait — R8 has arg5, but Windows wants arg3 in R8.
	// arg3 was in R10. Let me redo this.
	// Reload everything from FP to be safe.
	MOVQ a3+24(FP), R10
	MOVQ a4+32(FP), R9
	// Now: CX=arg1, DX=arg2, R10=arg3, R9=arg4
	// Need: R8=arg3, R9=arg4, [SP+32]=arg5
	MOVQ R10, R8      // arg3
	// arg5 goes on stack at [SP+32] (after shadow space)
	SUBQ $32+8, SP    // shadow + 1 stack arg
	MOVQ a5+40(FP), R10
	MOVQ R10, 32(SP)  // arg5 at stack slot
	CALL AX
	ADDQ $32+8, SP
s5done:
	MOVQ AX, ret+48(FP)
	MOVQ $0, ret+56(FP)
	MOVQ $0, ret+64(FP)
	RET

// func syscalln6(trap, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, uintptr)
TEXT ·syscalln6(SB), NOSPLIT, $0-72
	MOVQ trap+0(FP), AX
	MOVQ a1+8(FP), R12
	MOVQ a2+16(FP), R11
	MOVQ a3+24(FP), R10
	MOVQ a4+32(FP), R9
	MOVQ a5+40(FP), R8
	MOVL libc___hostos(SB), R13
	TESTL $_HOSTWINDOWS, R13
	JNZ  s6w
	// SysV: RDI, RSI, RDX, RCX, R8, R9
	MOVQ R12, DI
	MOVQ R11, SI
	MOVQ R10, DX
	MOVQ R9, CX
	MOVQ R8, R8  // arg5
	MOVQ a6+48(FP), R9  // arg6
	CALL AX
	JMP  s6done
s6w:
	// Windows: arg1=RCX, arg2=RDX, arg3=R8, arg4=R9
	//   arg5=[SP+32], arg6=[SP+40]
	SUBQ $32+16, SP   // shadow + 2 stack args
	MOVQ a5+40(FP), R13
	MOVQ R13, 32(SP)  // arg5
	MOVQ a6+48(FP), R13
	MOVQ R13, 40(SP)  // arg6
	MOVQ R12, CX      // arg1
	MOVQ R11, DX      // arg2
	MOVQ R10, R8      // arg3
	MOVQ a4+32(FP), R9 // arg4
	CALL AX
	ADDQ $32+16, SP
s6done:
	MOVQ AX, ret+56(FP)
	MOVQ $0, ret+64(FP)
	MOVQ $0, ret+72(FP)
	RET
