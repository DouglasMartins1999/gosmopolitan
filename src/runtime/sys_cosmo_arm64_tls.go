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

	fork                    uintptr
	pipe                    uintptr
	clockGettime            uintptr
	nanosleep               uintptr
	mmap                    uintptr
	jitSupported            uintptr
	jitProtect              uintptr
	icacheInv               uintptr
	pthreadCreate           uintptr
	pthreadExit             uintptr
	pthreadKill             uintptr
	pthreadSigmask          uintptr
	pthreadSetname          uintptr
	dispatchSemCreate       uintptr
	dispatchSemSignal       uintptr
	dispatchSemWait         uintptr
	dispatchWalltime        uintptr
	pthreadSelf             uintptr
	dispatchRelease         uintptr
	raise                   uintptr
	pthreadJoin             uintptr
	pthreadYield            uintptr
	pthreadStackMin         int32
	sizeofPthreadAttr       int32
	pthreadAttrInit         uintptr
	pthreadAttrDestroy      uintptr
	pthreadAttrSetstacksize uintptr
	pthreadAttrSetguardsize uintptr
	exit                    uintptr
	close                   uintptr
	munmap                  uintptr
	openat                  uintptr
	write                   uintptr
	read                    uintptr
	sigaction               uintptr
	pselect                 uintptr
	mprotect                uintptr
	sigaltstack             uintptr
	getentropy              uintptr
	semOpen                 uintptr
	semUnlink               uintptr
	semClose                uintptr
	semPost                 uintptr
	semWait                 uintptr
	semTrywait              uintptr
	getrlimit               uintptr
	setrlimit               uintptr
	dlopen                  uintptr
	dlsym                   uintptr
	dlclose                 uintptr
	dlerror                 uintptr
}

type syslibCall2Args struct {
	fn uintptr
	a1 uintptr
	a2 uintptr
	r0 uintptr
}

func syslib_call2_trampoline()

var pthreadKeyCreateName = []byte("pthread_key_create\x00")
var pthreadSetspecificName = []byte("pthread_setspecific\x00")
var cosmoTLSKey pthreadkey
var tlsDebugA = [2]byte{'A', '\n'}
var tlsDebugB = [2]byte{'B', '\n'}
var tlsDebugC = [2]byte{'C', '\n'}
var tlsDebugD = [2]byte{'D', '\n'}
var tlsDebugE = [2]byte{'E', '\n'}
var tlsDebugF = [2]byte{'F', '\n'}
var tlsDebugG = [2]byte{'G', '\n'}
var tlsDebugH = [2]byte{'H', '\n'}

//go:nosplit
func tlsDebugMark(msg *[2]byte) {
	write1(2, unsafe.Pointer(&msg[0]), 2)
}

//go:nosplit
func syslibCall2(fn, a1, a2 uintptr) uintptr {
	call := syslibCall2Args{fn: fn, a1: a1, a2: a2}
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(syslib_call2_trampoline)), unsafe.Pointer(&call))
	return call.r0
}

// tlsinitCosmoDarwin allocates a Darwin TLS slot for g using the loader's
// Syslib services so the resulting binary remains self-contained.
//
//go:nosplit
func tlsinitCosmoDarwin(tlsg *uintptr, tlsbase *[_PTHREAD_KEYS_MAX]uintptr) {
	tlsDebugMark(&tlsDebugA)
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.dlsym == 0 {
		tlsDebugMark(&tlsDebugB)
		abort()
	}

	// Ask dyld for the global process namespace instead of opening
	// libSystem by path. On Darwin arm64 this is available earlier and
	// avoids depending on an absolute loader-visible install name here.
	pthreadKeyCreate := syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadKeyCreateName[0])))
	pthreadSetspecific := syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadSetspecificName[0])))
	if pthreadKeyCreate == 0 || pthreadSetspecific == 0 {
		tlsDebugMark(&tlsDebugC)
		tlsDebugMark(&tlsDebugD)
		abort()
	}

	var k pthreadkey
	if int32(syslibCall2(pthreadKeyCreate, uintptr(unsafe.Pointer(&k)), 0)) != 0 {
		tlsDebugMark(&tlsDebugE)
		abort()
	}
	cosmoTLSKey = k

	const magic = 0xc476c475c47957
	if int32(syslibCall2(pthreadSetspecific, uintptr(k), magic)) != 0 {
		tlsDebugMark(&tlsDebugF)
		abort()
	}

	tlsDebugMark(&tlsDebugG)
	for i, x := range tlsbase {
		if x == magic {
			*tlsg = uintptr(i * goarch.PtrSize)
			syslibCall2(pthreadSetspecific, uintptr(k), 0)
			tlsDebugMark(&tlsDebugH)
			return
		}
	}
	tlsDebugMark(&tlsDebugF)
	abort()
}
