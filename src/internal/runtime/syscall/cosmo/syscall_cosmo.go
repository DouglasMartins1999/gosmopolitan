// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

// Package cosmo provides the syscall primitives required for the runtime
// on Cosmopolitan Libc.
package cosmo

import "unsafe"

// Host OS bit flags — must match runtime/cosmo_hostos.go.
const (
	HOSTWINDOWS     = 4
	HOSTXNU         = 8
	darwinSYSOpenat = 463
	darwinOCreat    = 0x200
	darwinOTrunc    = 0x400
	darwinONonblock = 0x4
	darwinOCloexec  = 0x1000000
)

var hostOS uint32

//go:nosplit
func SetHostOS(v uint32) {
	hostOS = v
}

//go:nosplit
func HostOS() uint32 {
	return hostOS
}

// syslib is the pointer to the APE loader's Syslib function table.
// Set by the runtime during osinit() on Darwin hosts.
var syslib uintptr

//go:nosplit
func SetSyslib(v uintptr) {
	syslib = v
}

//go:nosplit
func Syslib() uintptr {
	return syslib
}

// Syscall6 calls system call number 'num' with arguments a1-6.
func Syscall6(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr)

// DarwinSyscallTableAddr returns the address of the Darwin syscall translation table.
// Only available on arm64. Used by the syscall package for rawSyscallNoError.
func DarwinSyscallTableAddr() uintptr

// RawSyscallDarwin calls a Darwin syscall directly (SVC #0x80) without
// Linux→Darwin number translation. Used for syscalls where argument
// order differs between Linux and Darwin (e.g., mkdirat→mkdir).
func RawSyscallDarwin(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr)

func EpollCreate1(flags int32) (fd int32, errno uintptr) {
	r1, _, e := Syscall6(sysEpollCreate1, uintptr(flags), 0, 0, 0, 0, 0)
	return int32(r1), e
}

var _zero uintptr

func EpollWait(epfd int32, events []EpollEvent, maxev, waitms int32) (n int32, errno uintptr) {
	var ev unsafe.Pointer
	var raw [16 * 128]byte
	var rawLen uintptr
	if len(events) > 0 {
		ev = unsafe.Pointer(&raw[0])
		rawLen = selectedEpollEventLayout.ArgSize * uintptr(maxev)
	} else {
		ev = unsafe.Pointer(&_zero)
	}
	r1, _, e := Syscall6(sysEpollPwait, uintptr(epfd), uintptr(ev), uintptr(maxev), uintptr(waitms), 0, 0)
	if e == 0 && len(events) > 0 {
		stride := selectedEpollEventLayout.ArgSize
		dataOff := selectedEpollEventLayout.DataOffset
		if rawLen > uintptr(len(raw)) {
			rawLen = uintptr(len(raw))
		}
		_ = rawLen
		for i := 0; i < int(r1) && i < len(events); i++ {
			base := uintptr(i) * stride
			events[i].Events = *(*uint32)(unsafe.Pointer(&raw[base]))
			copy(events[i].Data[:], raw[base+dataOff:base+dataOff+8])
		}
	}
	return int32(r1), e
}

func EpollCtl(epfd, op, fd int32, event *EpollEvent) (errno uintptr) {
	var ptr uintptr
	var raw [16]byte
	if event != nil {
		*(*uint32)(unsafe.Pointer(&raw[0])) = event.Events
		copy(raw[selectedEpollEventLayout.DataOffset:selectedEpollEventLayout.DataOffset+8], event.Data[:])
		ptr = uintptr(unsafe.Pointer(&raw[0]))
	}
	_, _, e := Syscall6(sysEpollCtl, uintptr(epfd), uintptr(op), uintptr(fd), ptr, 0, 0)
	return e
}

func Eventfd(initval, flags int32) (fd int32, errno uintptr) {
	r1, _, e := Syscall6(sysEventfd2, uintptr(initval), uintptr(flags), 0, 0, 0, 0)
	return int32(r1), e
}

func Open(path *byte, mode int, perm uint32) (fd int, errno uintptr) {
	// Use SYS_OPENAT to match the syscall package.
	dfd := AT_FDCWD
	if HostOS()&HOSTXNU != 0 {
		if darwinMode, ok := darwinOpenFlags(mode | O_LARGEFILE); ok {
			r1, _, e := RawSyscallDarwin(darwinSYSOpenat, ^uintptr(1), uintptr(unsafe.Pointer(path)), uintptr(darwinMode), uintptr(perm), 0, 0)
			return int(r1), e
		}
		return -1, 22
	}
	r1, _, e := Syscall6(sysOpenat, uintptr(dfd), uintptr(unsafe.Pointer(path)), uintptr(mode|O_LARGEFILE), uintptr(perm), 0, 0)
	return int(r1), e
}

func darwinOpenFlags(mode int) (int, bool) {
	out := mode & 0x3
	rest := mode &^ 0x3

	mapBit := func(src, dst int) {
		if rest&src != 0 {
			out |= dst
			rest &^= src
		}
	}

	mapBit(O_CREAT, darwinOCreat)
	mapBit(O_TRUNC, darwinOTrunc)
	mapBit(O_NONBLOCK, darwinONonblock)
	mapBit(O_CLOEXEC, darwinOCloexec)
	rest &^= O_LARGEFILE

	return out, rest == 0
}

func Close(fd int) (errno uintptr) {
	_, _, e := Syscall6(sysClose, uintptr(fd), 0, 0, 0, 0, 0)
	return e
}

func Read(fd int, p []byte) (n int, errno uintptr) {
	var p0 unsafe.Pointer
	if len(p) > 0 {
		p0 = unsafe.Pointer(&p[0])
	} else {
		p0 = unsafe.Pointer(&_zero)
	}
	r1, _, e := Syscall6(sysRead, uintptr(fd), uintptr(p0), uintptr(len(p)), 0, 0, 0)
	return int(r1), e
}

func Pread(fd int, p []byte, offset int64) (n int, errno uintptr) {
	var p0 unsafe.Pointer
	if len(p) > 0 {
		p0 = unsafe.Pointer(&p[0])
	} else {
		p0 = unsafe.Pointer(&_zero)
	}
	r1, _, e := Syscall6(sysPread64, uintptr(fd), uintptr(p0), uintptr(len(p)), uintptr(offset), 0, 0)
	return int(r1), e
}
