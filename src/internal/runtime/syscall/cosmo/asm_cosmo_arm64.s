// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

#include "textflag.h"

// func Syscall6(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr)
//
// Dispatches to Darwin (SVC #0x80) or Linux (SVC #0) based on hostOS.
// On Darwin, translates Linux arm64 syscall numbers to Darwin numbers
// using a lookup table. Unmapped numbers return ENOSYS.
TEXT ·Syscall6(SB),NOSPLIT,$0-80
	MOVD	num+0(FP), R8
	MOVW	·hostOS(SB), R10
	CMP	$8, R10			// HOSTXNU
	BNE	linux_path

	// Darwin path: translate Linux syscall number to Darwin number.
	MOVD	$darwin_syscall_table(SB), R11
	ADD	R8<<2, R11, R11	// R11 = &table[linux_nr]
	MOVW	(R11), R16	// R16 = darwin number (0 = ENOSYS)
	CBZ	R16, darwin_enosys
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	a4+32(FP), R3
	MOVD	a5+40(FP), R4
	MOVD	a6+48(FP), R5
	WORD	$0xd4001001		// SVC #0x80
	BCS	darwin_err
	MOVD	R0, r1+56(FP)
	MOVD	R1, r2+64(FP)
	MOVD	ZR, errno+72(FP)
	RET

darwin_err:
	MOVD	$-1, R4
	MOVD	R4, r1+56(FP)
	MOVD	ZR, r2+64(FP)
	BL	darwin_errno_to_cosmo<>(SB)
	MOVD	R0, errno+72(FP)
	RET

darwin_enosys:
	MOVD	$-1, R4
	MOVD	R4, r1+56(FP)
	MOVD	ZR, r2+64(FP)
	MOVD	$38, R0			// ENOSYS
	MOVD	R0, errno+72(FP)
	RET

linux_path:
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	a4+32(FP), R3
	MOVD	a5+40(FP), R4
	MOVD	a6+48(FP), R5
	SVC
	CMN	$4095, R0
	BCC	ok
	MOVD	$-1, R4
	MOVD	R4, r1+56(FP)
	MOVD	ZR, r2+64(FP)
	NEG	R0, R0
	MOVD	R0, errno+72(FP)
	RET

ok:
	MOVD	R0, r1+56(FP)
	MOVD	R1, r2+64(FP)
	MOVD	ZR, errno+72(FP)
	RET

// func DarwinSyscallTableAddr() uintptr
// Returns the address of the Darwin syscall translation table.
// Used by the syscall package's rawSyscallNoError for cross-package access.
TEXT ·DarwinSyscallTableAddr(SB),NOSPLIT,$0-8
	MOVD	$darwin_syscall_table(SB), R0
	MOVD	R0, ret+0(FP)
	RET

// func RawSyscallDarwin(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr)
// Calls a Darwin syscall directly (SVC #0x80) without translation.
// Used for syscalls where argument order differs between Linux and Darwin.
TEXT ·RawSyscallDarwin(SB),NOSPLIT,$0-80
	MOVD	num+0(FP), R16
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	a4+32(FP), R3
	MOVD	a5+40(FP), R4
	MOVD	a6+48(FP), R5
	WORD	$0xd4001001
	BCS	raw_darwin_err
	MOVD	R0, r1+56(FP)
	MOVD	R1, r2+64(FP)
	MOVD	ZR, errno+72(FP)
	RET
raw_darwin_err:
	MOVD	$-1, R4
	MOVD	R4, r1+56(FP)
	MOVD	ZR, r2+64(FP)
	BL	darwin_errno_to_cosmo<>(SB)
	MOVD	R0, errno+72(FP)
	RET

// Translate Darwin/XNU errno values to Cosmopolitan/Linux errno values.
// Input/output in R0.
TEXT darwin_errno_to_cosmo<>(SB),NOSPLIT|NOFRAME,$0
	CMP	$35, R0		// EAGAIN / EWOULDBLOCK
	BEQ	darwin_errno_eagain
	CMP	$36, R0		// EINPROGRESS
	BEQ	darwin_errno_einprogress
	CMP	$37, R0		// EALREADY
	BEQ	darwin_errno_ealready
	CMP	$43, R0		// EPROTONOSUPPORT
	BEQ	darwin_errno_eprotonosupport
	CMP	$45, R0		// EOPNOTSUPP
	BEQ	darwin_errno_eopnotsupp
	CMP	$48, R0		// EADDRINUSE
	BEQ	darwin_errno_eaddrinuse
	CMP	$49, R0		// EADDRNOTAVAIL
	BEQ	darwin_errno_eaddrnotavail
	CMP	$53, R0		// ECONNABORTED
	BEQ	darwin_errno_econnaborted
	CMP	$54, R0		// ECONNRESET
	BEQ	darwin_errno_econnreset
	CMP	$56, R0		// EISCONN
	BEQ	darwin_errno_eisconn
	CMP	$57, R0		// ENOTCONN
	BEQ	darwin_errno_enotconn
	CMP	$60, R0		// ETIMEDOUT
	BEQ	darwin_errno_etimedout
	CMP	$61, R0		// ECONNREFUSED
	BEQ	darwin_errno_econnrefused
	RET

darwin_errno_eagain:
	MOVD	$11, R0		// EAGAIN
	RET
darwin_errno_einprogress:
	MOVD	$115, R0
	RET
darwin_errno_ealready:
	MOVD	$114, R0
	RET
darwin_errno_eprotonosupport:
	MOVD	$93, R0
	RET
darwin_errno_eopnotsupp:
	MOVD	$95, R0
	RET
darwin_errno_eaddrinuse:
	MOVD	$98, R0
	RET
darwin_errno_eaddrnotavail:
	MOVD	$99, R0
	RET
darwin_errno_econnaborted:
	MOVD	$103, R0
	RET
darwin_errno_econnreset:
	MOVD	$104, R0
	RET
darwin_errno_eisconn:
	MOVD	$106, R0
	RET
darwin_errno_enotconn:
	MOVD	$107, R0
	RET
darwin_errno_etimedout:
	MOVD	$110, R0
	RET
darwin_errno_econnrefused:
	MOVD	$111, R0
	RET

// Darwin syscall number lookup table, indexed by Linux arm64 syscall number.
// Each entry is a 32-bit Darwin syscall number. 0 means ENOSYS.
// Layout: darwin_syscall_table[linux_nr] = darwin_nr
//
// See ape/loader_syslib.h for Syslib table offsets (preferred for I/O).
// This table covers syscalls that go through raw SVC #0x80.

// Linux 0x00-0x0f: (unused on arm64)
DATA darwin_syscall_table+0x000(SB)/4, $0		// 0
DATA darwin_syscall_table+0x004(SB)/4, $0		// 1
DATA darwin_syscall_table+0x008(SB)/4, $0		// 2
DATA darwin_syscall_table+0x00c(SB)/4, $0		// 3
DATA darwin_syscall_table+0x010(SB)/4, $0		// 4
DATA darwin_syscall_table+0x014(SB)/4, $0		// 5
DATA darwin_syscall_table+0x018(SB)/4, $0		// 6
DATA darwin_syscall_table+0x01c(SB)/4, $0		// 7
DATA darwin_syscall_table+0x020(SB)/4, $0		// 8
DATA darwin_syscall_table+0x024(SB)/4, $0		// 9
DATA darwin_syscall_table+0x028(SB)/4, $0		// 10
DATA darwin_syscall_table+0x02c(SB)/4, $0		// 11
DATA darwin_syscall_table+0x030(SB)/4, $0		// 12
DATA darwin_syscall_table+0x034(SB)/4, $0		// 13
DATA darwin_syscall_table+0x038(SB)/4, $0		// 14
DATA darwin_syscall_table+0x03c(SB)/4, $0		// 15

// Linux 0x10-0x1f
DATA darwin_syscall_table+0x040(SB)/4, $0		// 16
DATA darwin_syscall_table+0x044(SB)/4, $0		// 17 GETCWD→(special)
DATA darwin_syscall_table+0x048(SB)/4, $0		// 18
DATA darwin_syscall_table+0x04c(SB)/4, $0		// 19
DATA darwin_syscall_table+0x050(SB)/4, $0		// 20
DATA darwin_syscall_table+0x054(SB)/4, $0		// 21
DATA darwin_syscall_table+0x058(SB)/4, $0		// 22
DATA darwin_syscall_table+0x05c(SB)/4, $41		// 23 DUP→dup(41)
DATA darwin_syscall_table+0x060(SB)/4, $90		// 24 DUP3→dup2(90)
DATA darwin_syscall_table+0x064(SB)/4, $92		// 25 FCNTL→fcntl(92)
DATA darwin_syscall_table+0x068(SB)/4, $0		// 26
DATA darwin_syscall_table+0x06c(SB)/4, $0		// 27
DATA darwin_syscall_table+0x070(SB)/4, $0		// 28
DATA darwin_syscall_table+0x074(SB)/4, $54		// 29 IOCTL→ioctl(54)
DATA darwin_syscall_table+0x078(SB)/4, $0		// 30
DATA darwin_syscall_table+0x07c(SB)/4, $0		// 31

// Linux 0x20-0x2f
DATA darwin_syscall_table+0x080(SB)/4, $131		// 32 FLOCK→flock(131)
DATA darwin_syscall_table+0x084(SB)/4, $14		// 33 MKNODAT→mknod(14)
DATA darwin_syscall_table+0x088(SB)/4, $475		// 34 MKDIRAT→mkdirat(475)
DATA darwin_syscall_table+0x08c(SB)/4, $472		// 35 UNLINKAT→unlinkat(472)
DATA darwin_syscall_table+0x090(SB)/4, $474		// 36 SYMLINKAT→symlinkat(474)
DATA darwin_syscall_table+0x094(SB)/4, $471		// 37 LINKAT→linkat(471)
DATA darwin_syscall_table+0x098(SB)/4, $465		// 38 RENAMEAT→renameat(465)
DATA darwin_syscall_table+0x09c(SB)/4, $0		// 39
DATA darwin_syscall_table+0x0a0(SB)/4, $0		// 40
DATA darwin_syscall_table+0x0a4(SB)/4, $0		// 41
DATA darwin_syscall_table+0x0a8(SB)/4, $0		// 42
DATA darwin_syscall_table+0x0ac(SB)/4, $157		// 43 STATFS→statfs(157)
DATA darwin_syscall_table+0x0b0(SB)/4, $158		// 44 FSTATFS→fstatfs(158)
DATA darwin_syscall_table+0x0b4(SB)/4, $200		// 45 TRUNCATE→truncate(200)
DATA darwin_syscall_table+0x0b8(SB)/4, $201		// 46 FTRUNCATE→ftruncate(201)
DATA darwin_syscall_table+0x0bc(SB)/4, $0		// 47
DATA darwin_syscall_table+0x0c0(SB)/4, $336		// 48 FACCESSAT→faccessat(336)
DATA darwin_syscall_table+0x0c4(SB)/4, $12		// 49 CHDIR→chdir(12)
DATA darwin_syscall_table+0x0c8(SB)/4, $13		// 50 FCHDIR→fchdir(13)
DATA darwin_syscall_table+0x0cc(SB)/4, $0		// 51
DATA darwin_syscall_table+0x0d0(SB)/4, $52		// 52 FCHMOD→fchmod(52)
DATA darwin_syscall_table+0x0d4(SB)/4, $0		// 53 FCHMODAT→(no direct equiv)
DATA darwin_syscall_table+0x0d8(SB)/4, $53		// 54 FCHOWN→fchown(53)
DATA darwin_syscall_table+0x0dc(SB)/4, $0		// 55 FCHOWNAT→(no direct equiv)
DATA darwin_syscall_table+0x0e0(SB)/4, $463		// 56 OPENAT→openat(463)
DATA darwin_syscall_table+0x0e4(SB)/4, $6		// 57 CLOSE→close(6)
DATA darwin_syscall_table+0x0e8(SB)/4, $0		// 58
DATA darwin_syscall_table+0x0ec(SB)/4, $42		// 59 PIPE2→pipe(42) [no pipe2 on Darwin]
DATA darwin_syscall_table+0x0f0(SB)/4, $0		// 60
DATA darwin_syscall_table+0x0f4(SB)/4, $0		// 61 GETDENTS64→(special)
DATA darwin_syscall_table+0x0f8(SB)/4, $199		// 62 LSEEK→lseek(199)
DATA darwin_syscall_table+0x0fc(SB)/4, $3		// 63 READ→read(3)
DATA darwin_syscall_table+0x100(SB)/4, $4		// 64 WRITE→write(4)
DATA darwin_syscall_table+0x104(SB)/4, $0		// 65
DATA darwin_syscall_table+0x108(SB)/4, $0		// 66
DATA darwin_syscall_table+0x10c(SB)/4, $153		// 67 PREAD64→pread(153)
DATA darwin_syscall_table+0x110(SB)/4, $154		// 68 PWRITE64→pwrite(154)
DATA darwin_syscall_table+0x114(SB)/4, $0		// 69
DATA darwin_syscall_table+0x118(SB)/4, $0		// 70
DATA darwin_syscall_table+0x11c(SB)/4, $0		// 71 SENDFILE→(special)
DATA darwin_syscall_table+0x120(SB)/4, $0		// 72
DATA darwin_syscall_table+0x124(SB)/4, $0		// 73
DATA darwin_syscall_table+0x128(SB)/4, $0		// 74
DATA darwin_syscall_table+0x12c(SB)/4, $0		// 75
DATA darwin_syscall_table+0x130(SB)/4, $0		// 76
DATA darwin_syscall_table+0x134(SB)/4, $0		// 77
DATA darwin_syscall_table+0x138(SB)/4, $473		// 78 READLINKAT→readlinkat(473)
DATA darwin_syscall_table+0x13c(SB)/4, $337		// 79 NEWFSTATAT→fstatat(337)
DATA darwin_syscall_table+0x140(SB)/4, $338		// 80 FSTAT→fstat(338)
DATA darwin_syscall_table+0x144(SB)/4, $36		// 81 SYNC→sync(36)
DATA darwin_syscall_table+0x148(SB)/4, $95		// 82 FSYNC→fsync(95)
DATA darwin_syscall_table+0x14c(SB)/4, $95		// 83 FDATASYNC→fsync(95)
DATA darwin_syscall_table+0x150(SB)/4, $0		// 84
DATA darwin_syscall_table+0x154(SB)/4, $0		// 85
DATA darwin_syscall_table+0x158(SB)/4, $0		// 86 UTIMENSAT→(special)
DATA darwin_syscall_table+0x15c(SB)/4, $0		// 87

// Linux 0x58-0x6f
DATA darwin_syscall_table+0x160(SB)/4, $0		// 88
DATA darwin_syscall_table+0x164(SB)/4, $0		// 89
DATA darwin_syscall_table+0x168(SB)/4, $0		// 90
DATA darwin_syscall_table+0x16c(SB)/4, $0		// 91
DATA darwin_syscall_table+0x170(SB)/4, $0		// 92
DATA darwin_syscall_table+0x174(SB)/4, $1		// 93 EXIT→exit(1)
DATA darwin_syscall_table+0x178(SB)/4, $1		// 94 EXIT_GROUP→exit(1)
DATA darwin_syscall_table+0x17c(SB)/4, $0		// 95
DATA darwin_syscall_table+0x180(SB)/4, $0		// 96 SET_TID_ADDRESS→(no equiv)
DATA darwin_syscall_table+0x184(SB)/4, $0		// 97
DATA darwin_syscall_table+0x188(SB)/4, $0		// 98 FUTEX→(handled by runtime)
DATA darwin_syscall_table+0x18c(SB)/4, $0		// 99
DATA darwin_syscall_table+0x190(SB)/4, $0		// 100
DATA darwin_syscall_table+0x194(SB)/4, $340		// 101 NANOSLEEP→nanosleep(340)
DATA darwin_syscall_table+0x198(SB)/4, $0		// 102
DATA darwin_syscall_table+0x19c(SB)/4, $0		// 103
DATA darwin_syscall_table+0x1a0(SB)/4, $0		// 104
DATA darwin_syscall_table+0x1a4(SB)/4, $0		// 105
DATA darwin_syscall_table+0x1a8(SB)/4, $0		// 106
DATA darwin_syscall_table+0x1ac(SB)/4, $0		// 107
DATA darwin_syscall_table+0x1b0(SB)/4, $0		// 108
DATA darwin_syscall_table+0x1b4(SB)/4, $0		// 109
DATA darwin_syscall_table+0x1b8(SB)/4, $0		// 110
DATA darwin_syscall_table+0x1bc(SB)/4, $0		// 111
DATA darwin_syscall_table+0x1c0(SB)/4, $0		// 112
DATA darwin_syscall_table+0x1c4(SB)/4, $0		// 113
DATA darwin_syscall_table+0x1c8(SB)/4, $0		// 114
DATA darwin_syscall_table+0x1cc(SB)/4, $0		// 115
DATA darwin_syscall_table+0x1d0(SB)/4, $0		// 116
DATA darwin_syscall_table+0x1d4(SB)/4, $0		// 117
DATA darwin_syscall_table+0x1d8(SB)/4, $0		// 118
DATA darwin_syscall_table+0x1dc(SB)/4, $0		// 119
DATA darwin_syscall_table+0x1e0(SB)/4, $0		// 120
DATA darwin_syscall_table+0x1e4(SB)/4, $0		// 121
DATA darwin_syscall_table+0x1e8(SB)/4, $0		// 122
DATA darwin_syscall_table+0x1ec(SB)/4, $0		// 123
DATA darwin_syscall_table+0x1f0(SB)/4, $281		// 124 SCHED_YIELD→sched_yield(281)
DATA darwin_syscall_table+0x1f4(SB)/4, $0		// 125
DATA darwin_syscall_table+0x1f8(SB)/4, $0		// 126
DATA darwin_syscall_table+0x1fc(SB)/4, $0		// 127
DATA darwin_syscall_table+0x200(SB)/4, $0		// 128
DATA darwin_syscall_table+0x204(SB)/4, $37		// 129 KILL→kill(37)
DATA darwin_syscall_table+0x208(SB)/4, $0		// 130
DATA darwin_syscall_table+0x20c(SB)/4, $0		// 131 TGKILL→(handled by runtime)

// Linux 0x84-0x9f
DATA darwin_syscall_table+0x210(SB)/4, $0		// 132
DATA darwin_syscall_table+0x214(SB)/4, $0		// 133
DATA darwin_syscall_table+0x218(SB)/4, $0		// 134
DATA darwin_syscall_table+0x21c(SB)/4, $0		// 135
DATA darwin_syscall_table+0x220(SB)/4, $0		// 136
DATA darwin_syscall_table+0x224(SB)/4, $0		// 137
DATA darwin_syscall_table+0x228(SB)/4, $0		// 138
DATA darwin_syscall_table+0x22c(SB)/4, $0		// 139
DATA darwin_syscall_table+0x230(SB)/4, $0		// 140
DATA darwin_syscall_table+0x234(SB)/4, $0		// 141
DATA darwin_syscall_table+0x238(SB)/4, $0		// 142
DATA darwin_syscall_table+0x23c(SB)/4, $0		// 143 SETREGID→(no equiv)
DATA darwin_syscall_table+0x240(SB)/4, $0		// 144 SETGID→(no equiv)
DATA darwin_syscall_table+0x244(SB)/4, $0		// 145 SETREUID→(no equiv)
DATA darwin_syscall_table+0x248(SB)/4, $23		// 146 SETUID→setuid(23)
DATA darwin_syscall_table+0x24c(SB)/4, $0		// 147 SETRESUID→(no equiv)
DATA darwin_syscall_table+0x250(SB)/4, $0		// 148
DATA darwin_syscall_table+0x254(SB)/4, $0		// 149 SETRESGID→(no equiv)
DATA darwin_syscall_table+0x258(SB)/4, $0		// 150
DATA darwin_syscall_table+0x25c(SB)/4, $0		// 151 SETFSUID→(no equiv)
DATA darwin_syscall_table+0x260(SB)/4, $0		// 152 SETFSGID→(no equiv)
DATA darwin_syscall_table+0x264(SB)/4, $0		// 153
DATA darwin_syscall_table+0x268(SB)/4, $82		// 154 SETPGID→setpgid(82)
DATA darwin_syscall_table+0x26c(SB)/4, $151		// 155 GETPGID→getpgid(151)
DATA darwin_syscall_table+0x270(SB)/4, $0		// 156
DATA darwin_syscall_table+0x274(SB)/4, $147		// 157 SETSID→setsid(147)
DATA darwin_syscall_table+0x278(SB)/4, $79		// 158 GETGROUPS→getgroups(79)
DATA darwin_syscall_table+0x27c(SB)/4, $80		// 159 SETGROUPS→setgroups(80)
DATA darwin_syscall_table+0x280(SB)/4, $0		// 160 UNAME→(no equiv)
DATA darwin_syscall_table+0x284(SB)/4, $0		// 161
DATA darwin_syscall_table+0x288(SB)/4, $0		// 162
DATA darwin_syscall_table+0x28c(SB)/4, $194		// 163 GETRLIMIT→getrlimit(194)
DATA darwin_syscall_table+0x290(SB)/4, $195		// 164 SETRLIMIT→setrlimit(195)
DATA darwin_syscall_table+0x294(SB)/4, $0		// 165
DATA darwin_syscall_table+0x298(SB)/4, $60		// 166 UMASK→umask(60)
DATA darwin_syscall_table+0x29c(SB)/4, $0		// 167
DATA darwin_syscall_table+0x2a0(SB)/4, $0		// 168
DATA darwin_syscall_table+0x2a4(SB)/4, $116		// 169 GETTIMEOFDAY→gettimeofday(116)
DATA darwin_syscall_table+0x2a8(SB)/4, $0		// 170
DATA darwin_syscall_table+0x2ac(SB)/4, $0		// 171
DATA darwin_syscall_table+0x2b0(SB)/4, $20		// 172 GETPID→getpid(20)
DATA darwin_syscall_table+0x2b4(SB)/4, $39		// 173 GETPPID→getppid(39)
DATA darwin_syscall_table+0x2b8(SB)/4, $24		// 174 GETUID→getuid(24)
DATA darwin_syscall_table+0x2bc(SB)/4, $25		// 175 GETEUID→geteuid(25)
DATA darwin_syscall_table+0x2c0(SB)/4, $43		// 176 GETGID→getgid(43)
DATA darwin_syscall_table+0x2c4(SB)/4, $43		// 177 GETEGID→getegid(43)
DATA darwin_syscall_table+0x2c8(SB)/4, $286		// 178 GETTID→thread_selfid(286)

// Linux 0xb3-0xdf (socket range)
DATA darwin_syscall_table+0x2cc(SB)/4, $0		// 179
DATA darwin_syscall_table+0x2d0(SB)/4, $0		// 180
DATA darwin_syscall_table+0x2d4(SB)/4, $0		// 181
DATA darwin_syscall_table+0x2d8(SB)/4, $0		// 182
DATA darwin_syscall_table+0x2dc(SB)/4, $0		// 183
DATA darwin_syscall_table+0x2e0(SB)/4, $0		// 184
DATA darwin_syscall_table+0x2e4(SB)/4, $0		// 185
DATA darwin_syscall_table+0x2e8(SB)/4, $0		// 186
DATA darwin_syscall_table+0x2ec(SB)/4, $0		// 187
DATA darwin_syscall_table+0x2f0(SB)/4, $0		// 188
DATA darwin_syscall_table+0x2f4(SB)/4, $0		// 189
DATA darwin_syscall_table+0x2f8(SB)/4, $0		// 190
DATA darwin_syscall_table+0x2fc(SB)/4, $0		// 191
DATA darwin_syscall_table+0x300(SB)/4, $0		// 192
DATA darwin_syscall_table+0x304(SB)/4, $0		// 193
DATA darwin_syscall_table+0x308(SB)/4, $0		// 194
DATA darwin_syscall_table+0x30c(SB)/4, $0		// 195
DATA darwin_syscall_table+0x310(SB)/4, $0		// 196
DATA darwin_syscall_table+0x314(SB)/4, $0		// 197 SHMDT→(no equiv)
DATA darwin_syscall_table+0x318(SB)/4, $97		// 198 SOCKET→socket(97)
DATA darwin_syscall_table+0x31c(SB)/4, $135		// 199 SOCKETPAIR→socketpair(135)
DATA darwin_syscall_table+0x320(SB)/4, $104		// 200 BIND→bind(104)
DATA darwin_syscall_table+0x324(SB)/4, $106		// 201 LISTEN→listen(106)
DATA darwin_syscall_table+0x328(SB)/4, $0		// 202
DATA darwin_syscall_table+0x32c(SB)/4, $98		// 203 CONNECT→connect(98)
DATA darwin_syscall_table+0x330(SB)/4, $32		// 204 GETSOCKNAME→getsockname(32)
DATA darwin_syscall_table+0x334(SB)/4, $31		// 205 GETPEERNAME→getpeername(31)
DATA darwin_syscall_table+0x338(SB)/4, $133		// 206 SENDTO→sendto(133)
DATA darwin_syscall_table+0x33c(SB)/4, $29		// 207 RECVFROM→recvfrom(29)
DATA darwin_syscall_table+0x340(SB)/4, $105		// 208 SETSOCKOPT→setsockopt(105)
DATA darwin_syscall_table+0x344(SB)/4, $118		// 209 GETSOCKOPT→getsockopt(118)
DATA darwin_syscall_table+0x348(SB)/4, $134		// 210 SHUTDOWN→shutdown(134)
DATA darwin_syscall_table+0x34c(SB)/4, $28		// 211 SENDMSG→sendmsg(28)
DATA darwin_syscall_table+0x350(SB)/4, $27		// 212 RECVMSG→recvmsg(27)

// Linux 0xd5-0xff
DATA darwin_syscall_table+0x354(SB)/4, $0		// 213
DATA darwin_syscall_table+0x358(SB)/4, $0		// 214
DATA darwin_syscall_table+0x35c(SB)/4, $73		// 215 MUNMAP→munmap(73)
DATA darwin_syscall_table+0x360(SB)/4, $0		// 216
DATA darwin_syscall_table+0x364(SB)/4, $0		// 217
DATA darwin_syscall_table+0x368(SB)/4, $0		// 218
DATA darwin_syscall_table+0x36c(SB)/4, $0		// 219
DATA darwin_syscall_table+0x370(SB)/4, $0		// 220 CLONE→(handled by runtime)
DATA darwin_syscall_table+0x374(SB)/4, $0		// 221
DATA darwin_syscall_table+0x378(SB)/4, $197		// 222 MMAP→mmap(197)
DATA darwin_syscall_table+0x37c(SB)/4, $0		// 223
DATA darwin_syscall_table+0x380(SB)/4, $0		// 224
DATA darwin_syscall_table+0x384(SB)/4, $0		// 225
DATA darwin_syscall_table+0x388(SB)/4, $74		// 226 MPROTECT→mprotect(74)
DATA darwin_syscall_table+0x38c(SB)/4, $0		// 227
DATA darwin_syscall_table+0x390(SB)/4, $0		// 228
DATA darwin_syscall_table+0x394(SB)/4, $0		// 229
DATA darwin_syscall_table+0x398(SB)/4, $0		// 230
DATA darwin_syscall_table+0x39c(SB)/4, $0		// 231
DATA darwin_syscall_table+0x3a0(SB)/4, $78		// 232 MINCORE→mincore(78)
DATA darwin_syscall_table+0x3a4(SB)/4, $75		// 233 MADVISE→madvise(75)
DATA darwin_syscall_table+0x3a8(SB)/4, $0		// 234
DATA darwin_syscall_table+0x3ac(SB)/4, $0		// 235
DATA darwin_syscall_table+0x3b0(SB)/4, $0		// 236
DATA darwin_syscall_table+0x3b4(SB)/4, $0		// 237
DATA darwin_syscall_table+0x3b8(SB)/4, $0		// 238
DATA darwin_syscall_table+0x3bc(SB)/4, $0		// 239
DATA darwin_syscall_table+0x3c0(SB)/4, $0		// 240
DATA darwin_syscall_table+0x3c4(SB)/4, $0		// 241
DATA darwin_syscall_table+0x3c8(SB)/4, $30		// 242 ACCEPT4→accept(30)
DATA darwin_syscall_table+0x3cc(SB)/4, $0		// 243
DATA darwin_syscall_table+0x3d0(SB)/4, $0		// 244
DATA darwin_syscall_table+0x3d4(SB)/4, $0		// 245
DATA darwin_syscall_table+0x3d8(SB)/4, $0		// 246
DATA darwin_syscall_table+0x3dc(SB)/4, $0		// 247
DATA darwin_syscall_table+0x3e0(SB)/4, $0		// 248
DATA darwin_syscall_table+0x3e4(SB)/4, $0		// 249
DATA darwin_syscall_table+0x3e8(SB)/4, $0		// 250
DATA darwin_syscall_table+0x3ec(SB)/4, $0		// 251
DATA darwin_syscall_table+0x3f0(SB)/4, $0		// 252
DATA darwin_syscall_table+0x3f4(SB)/4, $0		// 253
DATA darwin_syscall_table+0x3f8(SB)/4, $0		// 254
DATA darwin_syscall_table+0x3fc(SB)/4, $0		// 255
DATA darwin_syscall_table+0x400(SB)/4, $0		// 256
DATA darwin_syscall_table+0x404(SB)/4, $0		// 257
DATA darwin_syscall_table+0x408(SB)/4, $0		// 258
DATA darwin_syscall_table+0x40c(SB)/4, $0		// 259
DATA darwin_syscall_table+0x410(SB)/4, $7		// 260 WAIT4→wait4(7)
DATA darwin_syscall_table+0x414(SB)/4, $0		// 261 PRLIMIT64→(no equiv)

// Fill remaining entries up to index 295 with 0
DATA darwin_syscall_table+0x418(SB)/4, $0		// 262
DATA darwin_syscall_table+0x41c(SB)/4, $0		// 263
DATA darwin_syscall_table+0x420(SB)/4, $0		// 264
DATA darwin_syscall_table+0x424(SB)/4, $0		// 265
DATA darwin_syscall_table+0x428(SB)/4, $0		// 266
DATA darwin_syscall_table+0x42c(SB)/4, $0		// 267
DATA darwin_syscall_table+0x430(SB)/4, $0		// 268
DATA darwin_syscall_table+0x434(SB)/4, $0		// 269
DATA darwin_syscall_table+0x438(SB)/4, $0		// 270
DATA darwin_syscall_table+0x43c(SB)/4, $0		// 271
DATA darwin_syscall_table+0x440(SB)/4, $0		// 272
DATA darwin_syscall_table+0x444(SB)/4, $0		// 273
DATA darwin_syscall_table+0x448(SB)/4, $0		// 274
DATA darwin_syscall_table+0x44c(SB)/4, $0		// 275
DATA darwin_syscall_table+0x450(SB)/4, $0		// 276
DATA darwin_syscall_table+0x454(SB)/4, $0		// 277
DATA darwin_syscall_table+0x458(SB)/4, $0		// 278
DATA darwin_syscall_table+0x45c(SB)/4, $0		// 279
DATA darwin_syscall_table+0x460(SB)/4, $0		// 280
DATA darwin_syscall_table+0x464(SB)/4, $0		// 281
DATA darwin_syscall_table+0x468(SB)/4, $0		// 282
DATA darwin_syscall_table+0x46c(SB)/4, $0		// 283
DATA darwin_syscall_table+0x470(SB)/4, $0		// 284
DATA darwin_syscall_table+0x474(SB)/4, $0		// 285
DATA darwin_syscall_table+0x478(SB)/4, $0		// 286
DATA darwin_syscall_table+0x47c(SB)/4, $0		// 287
DATA darwin_syscall_table+0x480(SB)/4, $0		// 288
DATA darwin_syscall_table+0x484(SB)/4, $0		// 289
DATA darwin_syscall_table+0x488(SB)/4, $0		// 290
DATA darwin_syscall_table+0x48c(SB)/4, $0		// 291
DATA darwin_syscall_table+0x490(SB)/4, $0		// 292
DATA darwin_syscall_table+0x494(SB)/4, $0		// 293
DATA darwin_syscall_table+0x498(SB)/4, $0		// 294
DATA darwin_syscall_table+0x49c(SB)/4, $0		// 295
GLOBL darwin_syscall_table(SB), RODATA, $0x4A4
