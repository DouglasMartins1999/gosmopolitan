// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package runtime

import (
	"internal/abi"
	"internal/goarch"
	"unsafe"
)

const (
	_RTLD_LAZY    = 0x1
	_RTLD_DEFAULT = ^uintptr(1)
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
}

type syslibCall2Args struct {
	fn uintptr
	a1 uintptr
	a2 uintptr
	r0 uintptr
}

type syslibCall3Args struct {
	fn uintptr
	a1 uintptr
	a2 uintptr
	a3 uintptr
	r0 uintptr
}

type syslibCall6Args struct {
	fn uintptr
	a1 uintptr
	a2 uintptr
	a3 uintptr
	a4 uintptr
	a5 uintptr
	a6 uintptr
	r0 uintptr
}

func syslib_call2_trampoline()
func syslib_call3_trampoline()
func syslib_call6_trampoline()

var pthreadKeyCreateName = []byte("pthread_key_create\x00")
var pthreadSetspecificName = []byte("pthread_setspecific\x00")
var cosmoTLSKey pthreadkey
var cosmoDarwinPosixSpawnFn uintptr
var cosmoDarwinPosixSpawnFileActionsInitFn uintptr
var cosmoDarwinPosixSpawnFileActionsDestroyFn uintptr
var cosmoDarwinPosixSpawnFileActionsAddcloseFn uintptr
var cosmoDarwinPosixSpawnFileActionsAdddup2Fn uintptr
var cosmoDarwinPosixSpawnFileActionsAddchdirNPFn uintptr
var cosmoDarwinGosmoPosixSpawnFn uintptr

//go:nosplit
func syslibCall2(fn, a1, a2 uintptr) uintptr {
	call := syslibCall2Args{fn: fn, a1: a1, a2: a2}
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(syslib_call2_trampoline)), unsafe.Pointer(&call))
	return call.r0
}

//go:nosplit
func syslibCall3(fn, a1, a2, a3 uintptr) uintptr {
	call := syslibCall3Args{fn: fn, a1: a1, a2: a2, a3: a3}
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(syslib_call3_trampoline)), unsafe.Pointer(&call))
	return call.r0
}

//go:nosplit
func syslibCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr {
	call := syslibCall6Args{fn: fn, a1: a1, a2: a2, a3: a3, a4: a4, a5: a5, a6: a6}
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(syslib_call6_trampoline)), unsafe.Pointer(&call))
	return call.r0
}

// tlsinitCosmoDarwin allocates a Darwin TLS slot for g using the loader's
// Syslib services so the resulting binary remains self-contained.
//
//go:nosplit
func tlsinitCosmoDarwin(tlsg *uintptr, tlsbase *[_PTHREAD_KEYS_MAX]uintptr) {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.dlsym == 0 {
		abort()
	}

	// Ask dyld for the global process namespace instead of opening
	// libSystem by path. On Darwin arm64 this is available earlier and
	// avoids depending on an absolute loader-visible install name here.
	pthreadKeyCreate := syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadKeyCreateName[0])))
	pthreadSetspecific := syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadSetspecificName[0])))
	if pthreadKeyCreate == 0 || pthreadSetspecific == 0 {
		abort()
	}

	var k pthreadkey
	if int32(syslibCall2(pthreadKeyCreate, uintptr(unsafe.Pointer(&k)), 0)) != 0 {
		abort()
	}
	cosmoTLSKey = k

	const magic = 0xc476c475c47957
	if int32(syslibCall2(pthreadSetspecific, uintptr(k), magic)) != 0 {
		abort()
	}

	for i, x := range tlsbase {
		if x == magic {
			*tlsg = uintptr(i * goarch.PtrSize)
			syslibCall2(pthreadSetspecific, uintptr(k), 0)
			return
		}
	}
	abort()
}

//go:nosplit
func cosmoDarwinResolveSymbol(name *byte) uintptr {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.dlsym == 0 {
		return 0
	}
	return syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(name)))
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
	if syslib == nil || syslib.version < 13 {
		return
	}
	cosmoDarwinPosixSpawnFn = syslib.posixSpawn
	cosmoDarwinPosixSpawnFileActionsInitFn = syslib.posixSpawnFileActionsInit
	cosmoDarwinPosixSpawnFileActionsDestroyFn = syslib.posixSpawnFileActionsDestroy
	cosmoDarwinPosixSpawnFileActionsAddcloseFn = syslib.posixSpawnFileActionsAddclose
	cosmoDarwinPosixSpawnFileActionsAdddup2Fn = syslib.posixSpawnFileActionsAdddup2
	cosmoDarwinPosixSpawnFileActionsAddchdirNPFn = syslib.posixSpawnFileActionsAddchdirNP
	cosmoDarwinGosmoPosixSpawnFn = syslib.gosmoPosixSpawn
}

//go:linkname syscall_cosmoDarwinPosixSpawnAddr syscall.cosmoDarwinPosixSpawnAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnAddr() uintptr {
	return cosmoDarwinPosixSpawnFn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsInitAddr syscall.cosmoDarwinPosixSpawnFileActionsInitAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsInitAddr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsInitFn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsDestroyAddr syscall.cosmoDarwinPosixSpawnFileActionsDestroyAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsDestroyAddr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsDestroyFn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsAddcloseAddr syscall.cosmoDarwinPosixSpawnFileActionsAddcloseAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsAddcloseAddr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsAddcloseFn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsAdddup2Addr syscall.cosmoDarwinPosixSpawnFileActionsAdddup2Addr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsAdddup2Addr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsAdddup2Fn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr syscall.cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsAddchdirNPAddr() uintptr {
	return cosmoDarwinPosixSpawnFileActionsAddchdirNPFn
}

//go:linkname syscall_cosmoDarwinPosixSpawnFileActionsSize syscall.cosmoDarwinPosixSpawnFileActionsSize
//go:nosplit
func syscall_cosmoDarwinPosixSpawnFileActionsSize() uintptr {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.version < 12 {
		return 0
	}
	return uintptr(syslib.sizeofPosixSpawnFileActions)
}

//go:linkname syscall_cosmoDarwinSpawnReqAddr syscall.cosmoDarwinSpawnReqAddr
//go:nosplit
func syscall_cosmoDarwinSpawnReqAddr() uintptr {
	return cosmoDarwinGosmoPosixSpawnFn
}

//go:linkname syscall_cosmoDarwinCall2 syscall.cosmoDarwinCall2
//go:nosplit
func syscall_cosmoDarwinCall2(fn, a1, a2 uintptr) uintptr {
	return syslibCall2(fn, a1, a2)
}

var cosmoDarwinGetifaddrsFn uintptr
var cosmoDarwinFreeifaddrsFn uintptr
var cosmoGetifaddrsName = []byte("getifaddrs\x00")
var cosmoFreeifaddrsName = []byte("freeifaddrs\x00")

// net_cosmoDarwinGetifaddrs returns the libc getifaddrs function pointer.
//
//go:linkname net_cosmoDarwinGetifaddrs runtime.net_cosmoDarwinGetifaddrs
//go:nosplit
func net_cosmoDarwinGetifaddrs() uintptr {
	if cosmoDarwinGetifaddrsFn == 0 {
		cosmoDarwinGetifaddrsFn = cosmoDarwinResolveSymbol(&cosmoGetifaddrsName[0])
	}
	return cosmoDarwinGetifaddrsFn
}

// net_cosmoDarwinFreeifaddrs returns the libc freeifaddrs function pointer.
//
//go:linkname net_cosmoDarwinFreeifaddrs runtime.net_cosmoDarwinFreeifaddrs
//go:nosplit
func net_cosmoDarwinFreeifaddrs() uintptr {
	if cosmoDarwinFreeifaddrsFn == 0 {
		cosmoDarwinFreeifaddrsFn = cosmoDarwinResolveSymbol(&cosmoFreeifaddrsName[0])
	}
	return cosmoDarwinFreeifaddrsFn
}

//go:linkname syscall_cosmoDarwinCall3 syscall.cosmoDarwinCall3
//go:nosplit
func syscall_cosmoDarwinCall3(fn, a1, a2, a3 uintptr) uintptr {
	return syslibCall3(fn, a1, a2, a3)
}

//go:linkname syscall_cosmoDarwinCall6 syscall.cosmoDarwinCall6
//go:nosplit
func syscall_cosmoDarwinCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr {
	return syslibCall6(fn, a1, a2, a3, a4, a5, a6)
}
