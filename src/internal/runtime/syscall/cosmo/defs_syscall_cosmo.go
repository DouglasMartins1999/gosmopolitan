// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package cosmo

import "internal/goarch"

type syscallByArch [goarch.WASM + 1]uintptr

func (s syscallByArch) current() uintptr { return s[goarch.ArchFamily] }

// Syscall numbers for supported Cosmopolitan targets.
const (
	SYS_READ            = uintptr(0) // placeholder; see vars below
	SYS_WRITE           = uintptr(0)
	SYS_OPEN            = uintptr(0)
	SYS_CLOSE           = uintptr(0)
	SYS_MMAP            = uintptr(0)
	SYS_MPROTECT        = uintptr(0)
	SYS_MUNMAP          = uintptr(0)
	SYS_PREAD64         = uintptr(0)
	SYS_SCHED_YIELD     = uintptr(0)
	SYS_NANOSLEEP       = uintptr(0)
	SYS_GETPID          = uintptr(0)
	SYS_CLONE           = uintptr(0)
	SYS_EXIT            = uintptr(0)
	SYS_KILL            = uintptr(0)
	SYS_FCNTL           = uintptr(0)
	SYS_GETCWD          = uintptr(0)
	SYS_GETTID          = uintptr(0)
	SYS_FUTEX           = uintptr(0)
	SYS_SET_TID_ADDRESS = uintptr(0)
	SYS_EXIT_GROUP      = uintptr(0)
	SYS_EPOLL_CTL       = uintptr(0)
	SYS_OPENAT          = uintptr(0)
	SYS_EPOLL_PWAIT     = uintptr(0)
	SYS_EVENTFD2        = uintptr(0)
	SYS_EPOLL_CREATE1   = uintptr(0)
	SYS_PRCTL           = uintptr(0)
	SYS_EPOLL_PWAIT2    = 441
)

var (
	sysRead          = (syscallByArch{goarch.AMD64: 0, goarch.ARM64: 63}).current()
	sysWrite         = (syscallByArch{goarch.AMD64: 1, goarch.ARM64: 64}).current()
	sysOpen          = (syscallByArch{goarch.AMD64: 2, goarch.ARM64: 56}).current()
	sysClose         = (syscallByArch{goarch.AMD64: 3, goarch.ARM64: 57}).current()
	sysMmap          = (syscallByArch{goarch.AMD64: 9, goarch.ARM64: 222}).current()
	sysMprotect      = (syscallByArch{goarch.AMD64: 10, goarch.ARM64: 226}).current()
	sysMunmap        = (syscallByArch{goarch.AMD64: 11, goarch.ARM64: 215}).current()
	sysPread64       = (syscallByArch{goarch.AMD64: 17, goarch.ARM64: 67}).current()
	sysSchedYield    = (syscallByArch{goarch.AMD64: 24, goarch.ARM64: 124}).current()
	sysNanosleep     = (syscallByArch{goarch.AMD64: 35, goarch.ARM64: 101}).current()
	sysGetpid        = (syscallByArch{goarch.AMD64: 39, goarch.ARM64: 172}).current()
	sysClone         = (syscallByArch{goarch.AMD64: 56, goarch.ARM64: 220}).current()
	sysExit          = (syscallByArch{goarch.AMD64: 60, goarch.ARM64: 93}).current()
	sysKill          = (syscallByArch{goarch.AMD64: 62, goarch.ARM64: 129}).current()
	sysFcntl         = (syscallByArch{goarch.AMD64: 72, goarch.ARM64: 25}).current()
	sysGetcwd        = (syscallByArch{goarch.AMD64: 79, goarch.ARM64: 17}).current()
	sysGettid        = (syscallByArch{goarch.AMD64: 186, goarch.ARM64: 178}).current()
	sysFutex         = (syscallByArch{goarch.AMD64: 202, goarch.ARM64: 98}).current()
	sysSetTidAddress = (syscallByArch{goarch.AMD64: 218, goarch.ARM64: 96}).current()
	sysExitGroup     = (syscallByArch{goarch.AMD64: 231, goarch.ARM64: 94}).current()
	sysEpollCtl      = (syscallByArch{goarch.AMD64: 233, goarch.ARM64: 21}).current()
	sysOpenat        = (syscallByArch{goarch.AMD64: 257, goarch.ARM64: 56}).current()
	sysEpollPwait    = (syscallByArch{goarch.AMD64: 281, goarch.ARM64: 22}).current()
	sysEventfd2      = (syscallByArch{goarch.AMD64: 290, goarch.ARM64: 19}).current()
	sysEpollCreate1  = (syscallByArch{goarch.AMD64: 291, goarch.ARM64: 20}).current()
	sysPrctl         = (syscallByArch{goarch.AMD64: 157, goarch.ARM64: 167}).current()
)
