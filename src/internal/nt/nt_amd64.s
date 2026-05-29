// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "textflag.h"

// Host OS bitmask values from Cosmopolitan libc/dce.h.

// Function pointer variables resolved at runtime via PEB walking.
// These are set by resolveWindowsAPIs() in peb.go.

// func loadlibrary(name unsafe.Pointer) (uintptr, uintptr, uintptr)
TEXT ·loadlibrary(SB), NOSPLIT, $0-24
	MOVQ name+0(FP), DI
	MOVQ ·loadlibraryAddr(SB), AX
	TESTQ AX, AX
	JZ   llfail
	CALL AX
	MOVQ AX, ret+8(FP)
	MOVQ $0, ret+16(FP)
	MOVQ $0, ret+24(FP)
	RET
llfail:
	MOVQ $0, ret+8(FP)
	MOVQ $0, ret+16(FP)
	MOVQ $0, ret+24(FP)
	RET

// func freelibrary(h uintptr) (uintptr, uintptr, uintptr)
TEXT ·freelibrary(SB), NOSPLIT, $0-24
	MOVQ h+0(FP), DI
	MOVQ ·freelibraryAddr(SB), AX
	TESTQ AX, AX
	JZ   flfail
	CALL AX
	MOVQ AX, ret+8(FP)
	MOVQ $0, ret+16(FP)
	MOVQ $0, ret+24(FP)
	RET
flfail:
	MOVQ $0, ret+8(FP)
	MOVQ $0, ret+16(FP)
	MOVQ $0, ret+24(FP)
	RET

// func getprocaddress(h uintptr, name unsafe.Pointer) (uintptr, uintptr, uintptr)
TEXT ·getprocaddress(SB), NOSPLIT, $0-32
	MOVQ h+0(FP), DI
	MOVQ name+8(FP), SI
	MOVQ ·getprocaddressAddr(SB), AX
	TESTQ AX, AX
	JZ   gpafail
	CALL AX
	MOVQ AX, ret+16(FP)
	MOVQ $0, ret+24(FP)
	MOVQ $0, ret+32(FP)
	RET
gpafail:
	MOVQ $0, ret+16(FP)
	MOVQ $0, ret+24(FP)
	MOVQ $0, ret+32(FP)
	RET

// func getLastError() uint32
// Returns the last Windows error code via GetLastError.
// On non-Windows hosts, returns 0.
TEXT ·getLastError(SB), NOSPLIT, $0-8
	MOVL ·ntIsWindows(SB), R13
	TESTL R13, R13
	JNZ  glew
	// Non-Windows: return 0
	MOVL $0, ret+0(FP)
	RET
glew:
	// Windows: call GetLastError (no args, returns DWORD in EAX)
	MOVQ ·getlasterrorAddr(SB), AX
	TESTQ AX, AX
	JZ   glfail
	CALL AX
	MOVL AX, ret+0(FP)
	RET
glfail:
	MOVL $0, ret+0(FP)
	RET

// syscalln0–syscalln6 call raw function pointers from GetProcAddress.
// On Windows these are real Windows API functions expecting Windows x64
// calling convention (RCX, RDX, R8, R9 + 32-byte shadow space).
// On non-Windows hosts they use SysV (RDI, RSI, RDX, RCX, R8, R9).
// We check __hostos at runtime to select the correct convention.

// func syscalln0(trap uintptr) (uintptr, uintptr, uintptr)
TEXT ·syscalln0(SB), NOSPLIT, $0-24
	MOVQ trap+0(FP), AX
	MOVL ·ntIsWindows(SB), R13
	TESTL R13, R13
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
	MOVL ·ntIsWindows(SB), R13
	TESTL R13, R13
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
	MOVL ·ntIsWindows(SB), R13
	TESTL R13, R13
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
	MOVL ·ntIsWindows(SB), R13
	TESTL R13, R13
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
	MOVL ·ntIsWindows(SB), R13
	TESTL R13, R13
	JNZ  s4w
	MOVQ R12, DI
	MOVQ R11, SI
	MOVQ R10, DX
	MOVQ R9, CX
	CALL AX
	JMP  s4done
s4w:
	MOVQ R12, CX
	MOVQ R11, DX
	MOVQ R10, R8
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
	MOVL ·ntIsWindows(SB), R13
	TESTL R13, R13
	JNZ  s5w
	MOVQ R12, DI
	MOVQ R11, SI
	MOVQ R10, DX
	MOVQ R9, CX
	CALL AX
	JMP  s5done
s5w:
	MOVQ R12, CX
	MOVQ R11, DX
	MOVQ R10, R8
	SUBQ $32+8, SP
	MOVQ R9, 32(SP)
	MOVQ a4+32(FP), R9
	MOVQ a5+40(FP), R13
	MOVQ R13, 32(SP)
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
	MOVL ·ntIsWindows(SB), R13
	TESTL R13, R13
	JNZ  s6w
	MOVQ R12, DI
	MOVQ R11, SI
	MOVQ R10, DX
	MOVQ R9, CX
	MOVQ a6+48(FP), R9
	CALL AX
	JMP  s6done
s6w:
	SUBQ $32+16, SP
	MOVQ a5+40(FP), R13
	MOVQ R13, 32(SP)
	MOVQ a6+48(FP), R13
	MOVQ R13, 40(SP)
	MOVQ R12, CX
	MOVQ R11, DX
	MOVQ R10, R8
	MOVQ a4+32(FP), R9
	CALL AX
	ADDQ $32+16, SP
s6done:
	MOVQ AX, ret+56(FP)
	MOVQ $0, ret+64(FP)
	MOVQ $0, ret+72(FP)
	RET
