// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

import (
	"internal/goarch"
	"unsafe"
)

type cosmoSyslib struct {
	magic   int32
	version int32

	fork                            uintptr
	pipe                            uintptr
	clockGettime                    uintptr
	nanosleep                       uintptr
	mmap                            uintptr
	jitSupported                    uintptr
	jitProtect                      uintptr
	icacheInv                       uintptr
	pthreadCreate                   uintptr
	pthreadExit                     uintptr
	pthreadKill                     uintptr
	pthreadSigmask                  uintptr
	pthreadSetname                  uintptr
	dispatchSemCreate               uintptr
	dispatchSemSignal               uintptr
	dispatchSemWait                 uintptr
	dispatchWalltime                uintptr
	pthreadSelf                     uintptr
	dispatchRelease                 uintptr
	raise                           uintptr
	pthreadJoin                     uintptr
	pthreadYield                    uintptr
	pthreadStackMin                 int32
	sizeofPthreadAttr               int32
	pthreadAttrInit                 uintptr
	pthreadAttrDestroy              uintptr
	pthreadAttrSetstacksize         uintptr
	pthreadAttrSetguardsize         uintptr
	exit                            uintptr
	close                           uintptr
	munmap                          uintptr
	openat                          uintptr
	write                           uintptr
	read                            uintptr
	sigaction                       uintptr
	pselect                         uintptr
	mprotect                        uintptr
	sigaltstack                     uintptr
	getentropy                      uintptr
	semOpen                         uintptr
	semUnlink                       uintptr
	semClose                        uintptr
	semPost                         uintptr
	semWait                         uintptr
	semTrywait                      uintptr
	getrlimit                       uintptr
	setrlimit                       uintptr
	dlopen                          uintptr
	dlsym                           uintptr
	dlclose                         uintptr
	dlerror                         uintptr
	pthreadCPUNumberNP              uintptr
	sysctl                          uintptr
	sysctlbyname                    uintptr
	sysctlnametomib                 uintptr
	posixSpawn                      uintptr
	posixSpawnFileActionsInit       uintptr
	posixSpawnFileActionsDestroy    uintptr
	posixSpawnFileActionsAddclose   uintptr
	posixSpawnFileActionsAdddup2    uintptr
	posixSpawnFileActionsAddchdirNP uintptr
	sizeofPosixSpawnFileActions     int32
	gosmoPosixSpawn                 uintptr
	pthreadKeyCreate                uintptr
	pthreadSetspecific              uintptr
	pthreadMutexInit                uintptr
	pthreadMutexLock                uintptr
	pthreadMutexUnlock              uintptr
	pthreadMutexDestroy             uintptr
	pthreadCondInit                 uintptr
	pthreadCondWait                 uintptr
	pthreadCondTimedwaitRelativeNp  uintptr
	pthreadCondSignal               uintptr
	pthreadCondDestroy              uintptr
}

// tlsinitCosmoDarwin allocates a Darwin TLS slot for g using the loader's
// Syslib services so the resulting binary remains self-contained.
//
//go:nosplit
func tlsinitCosmoDarwin(tlsg *uintptr, tlsbase *[_PTHREAD_KEYS_MAX]uintptr) {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.pthreadKeyCreate == 0 || syslib.pthreadSetspecific == 0 {
		abort()
	}

	var k pthreadkey
	if int32(syslibCall2(syslib.pthreadKeyCreate, uintptr(unsafe.Pointer(&k)), 0)) != 0 {
		abort()
	}
	cosmoTLSKey = k

	const magic = 0xc476c475c47957
	if int32(syslibCall2(syslib.pthreadSetspecific, uintptr(k), magic)) != 0 {
		abort()
	}

	for i, x := range tlsbase {
		if x == magic {
			*tlsg = uintptr(i * goarch.PtrSize)
			syslibCall2(syslib.pthreadSetspecific, uintptr(k), 0)
			return
		}
	}
	abort()
}

//go:nosplit
func cosmoDarwinInitOptionalSymbols() {
	if !cosmoIsDarwin() {
		return
	}
	if cosmoDarwinPosixSpawnFn != 0 {
		return
	}
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil {
		return
	}
	if syslib.posixSpawn == 0 {
		return
	}
	cosmoDarwinPosixSpawnFn = syslib.posixSpawn
	cosmoDarwinPosixSpawnFileActionsInitFn = syslib.posixSpawnFileActionsInit
	cosmoDarwinPosixSpawnFileActionsDestroyFn = syslib.posixSpawnFileActionsDestroy
	cosmoDarwinPosixSpawnFileActionsAddcloseFn = syslib.posixSpawnFileActionsAddclose
	cosmoDarwinPosixSpawnFileActionsAdddup2Fn = syslib.posixSpawnFileActionsAdddup2
	cosmoDarwinPosixSpawnFileActionsAddchdirNPFn = syslib.posixSpawnFileActionsAddchdirNP
	cosmoDarwinGosmoPosixSpawnFn = syslib.gosmoPosixSpawn
	cosmoDarwinDlsymFn = syslib.dlsym
	if syslib.dlsym != 0 && cosmoDarwinErrnoFn == 0 {
		errnoName := [...]byte{'_', '_', 'e', 'r', 'r', 'o', 'r', 0}
		cosmoDarwinErrnoFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&errnoName[0])))
	}

	pthreadMutexInitFn = syslib.pthreadMutexInit
	pthreadMutexLockFn = syslib.pthreadMutexLock
	pthreadMutexUnlockFn = syslib.pthreadMutexUnlock
	pthreadCondInitFn = syslib.pthreadCondInit
	pthreadCondWaitFn = syslib.pthreadCondWait
	pthreadCondTimedwaitRelativeNpFn = syslib.pthreadCondTimedwaitRelativeNp
	pthreadCondSignalFn = syslib.pthreadCondSignal
	pthreadMutexDestroyFn = syslib.pthreadMutexDestroy
	pthreadCondDestroyFn = syslib.pthreadCondDestroy
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsSize syscall.cosmoDarwinPosixSpawnFileActionsSize
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsSize() uintptr {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil {
		return 0
	}
	if syslib.sizeofPosixSpawnFileActions != 0 {
		return uintptr(syslib.sizeofPosixSpawnFileActions)
	}
	// Fallback: posix_spawn_file_actions_t is 8 bytes on Darwin amd64.
	return 8
}
