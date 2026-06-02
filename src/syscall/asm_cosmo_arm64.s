// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

#include "textflag.h"

#define SYS_READ_LINUX 63
#define SYS_WRITE_LINUX 64
#define SYS_CLOSE_LINUX 57
#define SYS_OPENAT_LINUX 56
#define AT_FDCWD -100

#define SYS_READ_DARWIN 3
#define SYS_WRITE_DARWIN 4
#define SYS_CLOSE_DARWIN 6
#define SYS_OPENAT_DARWIN 463
#define DARWIN_AT_FDCWD -2

// func darwinHostCall2(fn, a1, a2 uintptr) uintptr
// Calls an arbitrary Darwin C ABI function pointer directly.
TEXT ·darwinHostCall2(SB),NOSPLIT,$0-32
	MOVD	fn+0(FP), R11
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	BL	(R11)
	MOVD	R0, ret+24(FP)
	RET

// func unameDarwinViaSyslib(buf *Utsname) int32
// Fills the Utsname struct using sysctlbyname via the Syslib table.
// Returns 0 on success, -1 on failure.
TEXT ·unameDarwinViaSyslib(SB),NOSPLIT,$40-12
	MOVD	R30, 0(RSP)
	MOVD	buf+0(FP), R20		// R20 = buf pointer
	
	// Call cosmo.Syslib() to get Syslib table pointer
	BL	·getSyslibPtr(SB)
	MOVD	R0, R12
	CBZ	R12, uname_darwin_fail
	
	// R12 = Syslib table pointer
	// R11 = sysctlbyname function pointer (at offset 424)
	MOVD	$424, R11
	ADD	R11, R12
	MOVD	(R12), R19		// R19 = sysctlbyname function
	
	// nout = 65 (buffer size)
	MOVD	$65, R21
	
	// Call sysctlbyname for each field
	// kern.ostype -> Sysname (offset 0)
	MOVD	$kern_ostype<>(SB), R0	// name
	MOVD	R20, R1			// oldp = &buf.Sysname
	MOVD	R21, 24(RSP)		// nout = 65
	ADD	$24, RSP, R2		// &nout
	MOVD	$0, R3			// newp = NULL
	MOVD	$0, R4			// newlen = 0
	BL	(R19)
	CBNZ	R0, uname_darwin_fail
	
	// kern.hostname -> Nodename (offset 65)
	ADD	$65, R20, R1
	MOVD	$kern_hostname<>(SB), R0
	MOVD	R21, 24(RSP)
	ADD	$24, RSP, R2
	MOVD	$0, R3
	MOVD	$0, R4
	BL	(R19)
	CBNZ	R0, uname_darwin_fail
	
	// kern.osrelease -> Release (offset 130)
	ADD	$130, R20, R1
	MOVD	$kern_osrelease<>(SB), R0
	MOVD	R21, 24(RSP)
	ADD	$24, RSP, R2
	MOVD	$0, R3
	MOVD	$0, R4
	BL	(R19)
	CBNZ	R0, uname_darwin_fail
	
	// kern.version -> Version (offset 195)
	ADD	$195, R20, R1
	MOVD	$kern_version<>(SB), R0
	MOVD	R21, 24(RSP)
	ADD	$24, RSP, R2
	MOVD	$0, R3
	MOVD	$0, R4
	BL	(R19)
	CBNZ	R0, uname_darwin_fail
	
	// hw.machine -> Machine (offset 260)
	ADD	$260, R20, R1
	MOVD	$hw_machine<>(SB), R0
	MOVD	R21, 24(RSP)
	ADD	$24, RSP, R2
	MOVD	$0, R3
	MOVD	$0, R4
	BL	(R19)
	CBNZ	R0, uname_darwin_fail
	
	// Success
	MOVD	0(RSP), R30
	MOVW	$0, ret+8(FP)
	RET

uname_darwin_fail:
	MOVD	0(RSP), R30
	MOVW	$0, R0
	MOVW	$1, R1
	SUBW	R1, R0, R0		// R0 = -1
	MOVW	R0, ret+8(FP)
	RET

// String constants for sysctl names
DATA kern_ostype<>+0(SB)/12, $"kern.ostype"
GLOBL kern_ostype<>(SB), RODATA|NOPTR, $12

DATA kern_hostname<>+0(SB)/13, $"kern.hostname"
GLOBL kern_hostname<>(SB), RODATA|NOPTR, $13

DATA kern_osrelease<>+0(SB)/14, $"kern.osrelease"
GLOBL kern_osrelease<>(SB), RODATA|NOPTR, $14

DATA kern_version<>+0(SB)/12, $"kern.version"
GLOBL kern_version<>(SB), RODATA|NOPTR, $12

DATA hw_machine<>+0(SB)/11, $"hw.machine"
GLOBL hw_machine<>(SB), RODATA|NOPTR, $11

// func rawSyscall6Darwin(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
// Fast-path for the 4 most common syscalls. Called from RawSyscall6 when hostOS=XNU.
TEXT ·rawSyscall6Darwin(SB),NOSPLIT,$0-80
	MOVD	trap+0(FP), R8
	CMP	$SYS_READ_LINUX, R8
	BEQ	darwin_read
	CMP	$SYS_WRITE_LINUX, R8
	BEQ	darwin_write
	CMP	$SYS_CLOSE_LINUX, R8
	BEQ	darwin_close
	CMP	$SYS_OPENAT_LINUX, R8
	BEQ	darwin_openat
	B	darwin_enosys

darwin_read:
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	$SYS_READ_DARWIN, R16
	WORD	$0xd4001001
	B	darwin_done

darwin_write:
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	$SYS_WRITE_DARWIN, R16
	WORD	$0xd4001001
	B	darwin_done

darwin_close:
	MOVD	a1+8(FP), R0
	MOVD	$SYS_CLOSE_DARWIN, R16
	WORD	$0xd4001001
	B	darwin_done

darwin_openat:
	MOVD	a1+8(FP), R9
	CMP	$AT_FDCWD, R9
	BNE	darwin_openat_dirfd_ok
	MOVD	$DARWIN_AT_FDCWD, R0
	B	darwin_openat_dirfd_set
darwin_openat_dirfd_ok:
	MOVD	R9, R0
darwin_openat_dirfd_set:
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	a4+32(FP), R3
	MOVD	$SYS_OPENAT_DARWIN, R16
	WORD	$0xd4001001
	B	darwin_done

darwin_done:
	BCS	darwin_err
	MOVD	R0, r1+56(FP)
	MOVD	R1, r2+64(FP)
	MOVD	ZR, err+72(FP)
	RET

darwin_err:
	MOVD	$-1, R4
	MOVD	R4, r1+56(FP)
	MOVD	ZR, r2+64(FP)
	BL	darwin_errno_to_cosmo<>(SB)
	MOVD	R0, err+72(FP)
	RET

darwin_enosys:
	MOVD	$-1, R4
	MOVD	R4, r1+56(FP)
	MOVD	ZR, r2+64(FP)
	MOVD	$78, R0
	MOVD	R0, err+72(FP)
	RET

// func rawSyscallNoError(trap uintptr, a1, a2, a3 uintptr) (r1, r2 uintptr)
// Darwin-aware: uses _cosmo_hostOS and _darwinTableAddr for translation.
TEXT ·rawSyscallNoError(SB),NOSPLIT,$0-48
	MOVD	trap+0(FP), R8
	MOVW	·_cosmo_hostOS(SB), R10
	CMP	$8, R10			// HOSTXNU
	BNE	rne_linux

	// Darwin: lookup translated syscall number from table
	MOVD	·_darwinTableAddr(SB), R11
	CBZ	R11, rne_enosys
	ADD	R8<<2, R11, R11
	MOVW	(R11), R16
	CBZ	R16, rne_enosys
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	WORD	$0xd4001001
	BCS	rne_darwin_err
	MOVD	R0, r1+32(FP)
	MOVD	R1, r2+40(FP)
	RET

rne_darwin_err:
	MOVD	$-1, R0
	MOVD	R0, r1+32(FP)
	MOVD	ZR, r2+40(FP)
	RET

rne_enosys:
	MOVD	$-1, R0
	MOVD	R0, r1+32(FP)
	MOVD	ZR, r2+40(FP)
	RET

rne_linux:
	MOVD	a1+8(FP), R0
	MOVD	a2+16(FP), R1
	MOVD	a3+24(FP), R2
	MOVD	$0, R3
	MOVD	$0, R4
	MOVD	$0, R5
	SVC
	MOVD	R0, r1+32(FP)
	MOVD	R1, r2+40(FP)
	RET

// func rawVforkSyscall(trap, a1, a2, a3 uintptr) (r1, err uintptr)
// Not used by cosmo (uses pthread_create for process creation).
TEXT ·rawVforkSyscall(SB),NOSPLIT,$0-48
	MOVD	$-1, R0
	MOVD	R0, r1+32(FP)
	MOVD	$38, R0		// ENOSYS
	MOVD	R0, err+40(FP)
	RET

// Darwin stat syscall numbers (direct, not through translation table).
#define SYS_DARWIN_STAT    338
#define SYS_DARWIN_FSTAT   339
#define SYS_DARWIN_LSTAT   340
#define SYS_DARWIN_FSTATAT 470

// func darwinFstatat(dirfd int, path *byte, buf *byte, flags int) int32
// Returns 0 on success, errno on error.
TEXT ·darwinFstatat(SB),NOSPLIT,$0-36
	MOVW	dirfd+0(FP), R0
	MOVD	path+8(FP), R1
	MOVD	buf+16(FP), R2
	MOVW	flags+24(FP), R3
	MOVD	$SYS_DARWIN_FSTATAT, R16
	WORD	$0xd4001001
	BCS	darwin_fstatat_err
	MOVW	$0, ret+32(FP)
	RET
darwin_fstatat_err:
	BL	darwin_errno_to_cosmo<>(SB)
	MOVW	R0, ret+32(FP)
	RET

// func darwinStat(path *byte, buf *byte) int32
TEXT ·darwinStat(SB),NOSPLIT,$0-20
	MOVD	path+0(FP), R0
	MOVD	buf+8(FP), R1
	MOVD	$SYS_DARWIN_STAT, R16
	WORD	$0xd4001001
	BCS	darwin_stat_err
	MOVW	$0, ret+16(FP)
	RET
darwin_stat_err:
	BL	darwin_errno_to_cosmo<>(SB)
	MOVW	R0, ret+16(FP)
	RET

// func darwinFstat(fd int, buf *byte) int32
TEXT ·darwinFstat(SB),NOSPLIT,$0-20
	MOVW	fd+0(FP), R0
	MOVD	buf+8(FP), R1
	MOVD	$SYS_DARWIN_FSTAT, R16
	WORD	$0xd4001001
	BCS	darwin_fstat_err
	MOVW	$0, ret+16(FP)
	RET
darwin_fstat_err:
	BL	darwin_errno_to_cosmo<>(SB)
	MOVW	R0, ret+16(FP)
	RET

// func darwinLstat(path *byte, buf *byte) int32
TEXT ·darwinLstat(SB),NOSPLIT,$0-20
	MOVD	path+0(FP), R0
	MOVD	buf+8(FP), R1
	MOVD	$SYS_DARWIN_LSTAT, R16
	WORD	$0xd4001001
	BCS	darwin_lstat_err
	MOVW	$0, ret+16(FP)
	RET
darwin_lstat_err:
	BL	darwin_errno_to_cosmo<>(SB)
	MOVW	R0, ret+16(FP)
	RET

// Translate Darwin/XNU errno values to Cosmopolitan/Linux errno values.
// Input/output in R0.
TEXT darwin_errno_to_cosmo<>(SB),NOSPLIT|NOFRAME,$0
	CMP	$1, R0		// EPERM
	BEQ	darwin_eperm
	CMP	$2, R0		// ENOENT
	BEQ	darwin_enoent
	CMP	$4, R0		// EINTR
	BEQ	darwin_eintr
	CMP	$5, R0		// EIO
	BEQ	darwin_eio
	CMP	$9, R0		// EBADF
	BEQ	darwin_ebadf
	CMP	$12, R0		// ENOMEM
	BEQ	darwin_enomem
	CMP	$13, R0		// EACCES
	BEQ	darwin_eacces
	CMP	$14, R0		// EFAULT
	BEQ	darwinefault
	CMP	$17, R0		// EEXIST
	BEQ	darwin_eexist
	CMP	$20, R0		// ENOTDIR
	BEQ	darwin_enotdir
	CMP	$21, R0		// EISDIR
	BEQ	darwin_eisdir
	CMP	$22, R0		// EINVAL
	BEQ	darwin_einval
	CMP	$23, R0		// ENFILE
	BEQ	darwin_enfile
	CMP	$24, R0		// EMFILE
	BEQ	darwin_emfile
	CMP	$28, R0		// ENOSPC
	BEQ	darwin_enospc
	CMP	$30, R0		// EROFS
	BEQ	darwin_erofs
	CMP	$34, R0		// ERANGE
	BEQ	darwin_erange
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
	CMP	$62, R0		// ELOOP
	BEQ	darwin_errno_eloop
	CMP	$63, R0		// ENAMETOOLONG
	BEQ	darwin_errno_enametoolong
	CMP	$66, R0		// ENOTEMPTY
	BEQ	darwin_enotempty
	CMP	$78, R0		// ENOSYS
	BEQ	darwin_enosys
	RET

darwin_eperm:
	MOVD	$1, R0
	RET
darwin_enoent:
	MOVD	$2, R0
	RET
darwin_eintr:
	MOVD	$4, R0
	RET
darwin_eio:
	MOVD	$5, R0
	RET
darwin_ebadf:
	MOVD	$9, R0
	RET
darwin_enomem:
	MOVD	$12, R0
	RET
darwin_eacces:
	MOVD	$13, R0
	RET
darwinefault:
	MOVD	$14, R0
	RET
darwin_eexist:
	MOVD	$17, R0
	RET
darwin_enotdir:
	MOVD	$20, R0
	RET
darwin_eisdir:
	MOVD	$21, R0
	RET
darwin_einval:
	MOVD	$22, R0
	RET
darwin_enfile:
	MOVD	$23, R0
	RET
darwin_emfile:
	MOVD	$24, R0
	RET
darwin_enospc:
	MOVD	$28, R0
	RET
darwin_erofs:
	MOVD	$30, R0
	RET
darwin_erange:
	MOVD	$34, R0
	RET
darwin_errno_eagain:
	MOVD	$11, R0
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
darwin_errno_eloop:
	MOVD	$40, R0
	RET
darwin_errno_enametoolong:
	MOVD	$36, R0
	RET
darwin_enotempty:
	MOVD	$39, R0
	RET
darwin_enosys:
	MOVD	$38, R0
	RET
