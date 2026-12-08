// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

import (
	"internal/goarch"
	"internal/runtime/sys"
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

type syslibCall2Args struct {
	fn uintptr
	a1 uintptr
	a2 uintptr
	r0 uintptr
}

type pthreadKeyCreateArgs struct {
	key        *pthreadkey
	destructor uintptr
}

type pthreadSetspecificArgs struct {
	key   pthreadkey
	value uintptr
}

type dlsymArgs struct {
	handle uintptr
	name   uintptr
	r0     uintptr
}

type sysctlbynameArgs struct {
	name    uintptr
	oldp    uintptr
	oldlenp uintptr
	newp    uintptr
	newlen  uintptr
	r0      uintptr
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
var cosmo_darwin_pthread_key_create_trampoline_addr uintptr
var cosmo_darwin_pthread_setspecific_trampoline_addr uintptr

// Trampoline entry points live in data symbols (GLOBL/DATA in the assembly):
// abi.FuncPCABI0 on a body-less declaration yields no entry point on some
// architectures, which made asmcgocall jump to address 0.
var syslib_call2_trampoline_addr uintptr
var syslib_call3_trampoline_addr uintptr
var syslib_call6_trampoline_addr uintptr

//go:nosplit
func cosmoLibcCall(fn, arg unsafe.Pointer) {
	gp := getg()
	var mp *m
	if gp != nil {
		mp = gp.m
	}
	if mp != nil && mp.libcallsp == 0 {
		mp.libcallg.set(gp)
		mp.libcallpc = sys.GetCallerPC()
		mp.libcallsp = sys.GetCallerSP()
	} else {
		mp = nil
	}
	asmcgocall(fn, arg)
	if mp != nil {
		mp.libcallsp = 0
	}
}

var cosmoTLSKey pthreadkey
var cosmoDarwinPosixSpawnFn uintptr
var cosmoDarwinPosixSpawnFileActionsInitFn uintptr
var cosmoDarwinPosixSpawnFileActionsDestroyFn uintptr
var cosmoDarwinPosixSpawnFileActionsAddcloseFn uintptr
var cosmoDarwinPosixSpawnFileActionsAdddup2Fn uintptr
var cosmoDarwinPosixSpawnFileActionsAddchdirNPFn uintptr
var cosmoDarwinGosmoPosixSpawnFn uintptr
var cosmoDarwinDlsymFn uintptr
var cosmoDarwinErrnoFn uintptr
var cosmoDarwinSysctlbynameFn uintptr
var cosmoDarwinTLSKeyCreateFn uintptr
var cosmoDarwinTLSSetspecificFn uintptr

//go:nosplit
//go:cgo_unsafe_args
func g0_cosmoDarwinPthreadKeyCreate(k *pthreadkey, destructor uintptr) int32 {
	ret := asmcgocall(unsafe.Pointer(cosmo_darwin_pthread_key_create_trampoline_addr), unsafe.Pointer(&k))
	KeepAlive(k)
	return ret
}

//go:nosplit
//go:cgo_unsafe_args
func g0_cosmoDarwinPthreadSetspecific(k pthreadkey, value uintptr) int32 {
	return asmcgocall(unsafe.Pointer(cosmo_darwin_pthread_setspecific_trampoline_addr), unsafe.Pointer(&k))
}

//go:nosplit
func g0_cosmoDarwinSysctlbyname(name, oldp, oldlenp, newp, newlen uintptr) uintptr {
	return syslibCall6(cosmoDarwinSysctlbynameFn, name, oldp, oldlenp, newp, newlen, 0)
}

//go:nosplit
func syslibCall2(fn, a1, a2 uintptr) uintptr {
	call := syslibCall2Args{fn: fn, a1: a1, a2: a2}
	cosmoLibcCall(unsafe.Pointer(syslib_call2_trampoline_addr), unsafe.Pointer(&call))
	return call.r0
}

//go:nosplit
func syslibCall3(fn, a1, a2, a3 uintptr) uintptr {
	call := syslibCall3Args{fn: fn, a1: a1, a2: a2, a3: a3}
	cosmoLibcCall(unsafe.Pointer(syslib_call3_trampoline_addr), unsafe.Pointer(&call))
	return call.r0
}

//go:nosplit
func syslibCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr {
	call := syslibCall6Args{fn: fn, a1: a1, a2: a2, a3: a3, a4: a4, a5: a5, a6: a6}
	cosmoLibcCall(unsafe.Pointer(syslib_call6_trampoline_addr), unsafe.Pointer(&call))
	return call.r0
}

//go:nosplit
func cosmoDarwinResolveSymbol(name *byte) uintptr {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil || syslib.dlsym == 0 {
		return 0
	}
	return syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(name)))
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

//go:linkname syscall_cosmoDarwinSpawnReqAddr syscall.cosmoDarwinSpawnReqAddr
//go:nosplit
func syscall_cosmoDarwinSpawnReqAddr() uintptr {
	return cosmoDarwinGosmoPosixSpawnFn
}

//go:linkname syscall_cosmoDarwinDlsymAddr syscall.cosmoDarwinDlsymAddr
//go:nosplit
func syscall_cosmoDarwinDlsymAddr() uintptr {
	return cosmoDarwinDlsymFn
}

//go:linkname syscall_cosmoDarwinCall2 syscall.cosmoDarwinCall2
//go:nosplit
func syscall_cosmoDarwinCall2(fn, a1, a2 uintptr) uintptr {
	return syslibCall2(fn, a1, a2)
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

func cosmoDarwinCallErrnoRet(r0 uintptr) (uintptr, uintptr) {
	if int64(r0) >= 0 {
		return r0, 0
	}
	if cosmoDarwinErrnoFn == 0 {
		return 0, _EINVAL
	}
	p := syslibCall2(cosmoDarwinErrnoFn, 0, 0)
	if p == 0 {
		return 0, _EINVAL
	}
	errno := *(*int32)(unsafe.Pointer(p))
	if errno == 0 {
		return 0, _EINVAL
	}
	return 0, uintptr(errno)
}

//go:linkname syscall_cosmoDarwinCallErrno2 syscall.cosmoDarwinCallErrno2
//go:nosplit
func syscall_cosmoDarwinCallErrno2(fn, a1, a2 uintptr) (uintptr, uintptr) {
	return cosmoDarwinCallErrnoRet(syslibCall2(fn, a1, a2))
}

//go:linkname syscall_cosmoDarwinCallErrno3 syscall.cosmoDarwinCallErrno3
//go:nosplit
func syscall_cosmoDarwinCallErrno3(fn, a1, a2, a3 uintptr) (uintptr, uintptr) {
	return cosmoDarwinCallErrnoRet(syslibCall3(fn, a1, a2, a3))
}

//go:linkname syscall_cosmoDarwinCallErrno6 syscall.cosmoDarwinCallErrno6
//go:nosplit
func syscall_cosmoDarwinCallErrno6(fn, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr) {
	return cosmoDarwinCallErrnoRet(syslibCall6(fn, a1, a2, a3, a4, a5, a6))
}

var pthreadKeyCreateName = []byte("pthread_key_create\x00")
var pthreadSetspecificName = []byte("pthread_setspecific\x00")

//go:nosplit
func cosmoDarwinResolveOrDlsym(syslib *cosmoSyslib, direct uintptr, name *byte) uintptr {
	if direct != 0 {
		return direct
	}
	if syslib == nil || syslib.dlsym == 0 {
		return 0
	}
	return syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(name)))
}

//go:nosplit
func cosmoDarwinInitPthreadFnsFromNames(syslib *cosmoSyslib) {
	if syslib == nil || syslib.dlsym == 0 {
		return
	}
	pthreadMutexInitFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadMutexInitName[0])))
	pthreadMutexLockFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadMutexLockName[0])))
	pthreadMutexUnlockFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadMutexUnlockName[0])))
	pthreadCondInitFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondInitName[0])))
	pthreadCondWaitFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondWaitName[0])))
	pthreadCondTimedwaitRelativeNpFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondTimedwaitRelativeNpName[0])))
	pthreadCondSignalFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondSignalName[0])))
	pthreadMutexDestroyFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadMutexDestroyName[0])))
	pthreadCondDestroyFn = syslibCall2(syslib.dlsym, _RTLD_DEFAULT, uintptr(unsafe.Pointer(&pthreadCondDestroyName[0])))
}

//go:nosplit
func cosmoDarwinInitSharedSymbols(syslib *cosmoSyslib) {
	if syslib == nil || syslib.posixSpawn == 0 {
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
	if syslib.pthreadMutexInit != 0 &&
		syslib.pthreadMutexLock != 0 &&
		syslib.pthreadMutexUnlock != 0 &&
		syslib.pthreadCondInit != 0 &&
		syslib.pthreadCondWait != 0 &&
		syslib.pthreadCondTimedwaitRelativeNp != 0 &&
		syslib.pthreadCondSignal != 0 &&
		syslib.pthreadMutexDestroy != 0 &&
		syslib.pthreadCondDestroy != 0 {
		pthreadMutexInitFn = syslib.pthreadMutexInit
		pthreadMutexLockFn = syslib.pthreadMutexLock
		pthreadMutexUnlockFn = syslib.pthreadMutexUnlock
		pthreadCondInitFn = syslib.pthreadCondInit
		pthreadCondWaitFn = syslib.pthreadCondWait
		pthreadCondTimedwaitRelativeNpFn = syslib.pthreadCondTimedwaitRelativeNp
		pthreadCondSignalFn = syslib.pthreadCondSignal
		pthreadMutexDestroyFn = syslib.pthreadMutexDestroy
		pthreadCondDestroyFn = syslib.pthreadCondDestroy
		return
	}
	cosmoDarwinInitPthreadFnsFromNames(syslib)
}

//go:nosplit
func cosmoDarwinInitTLS(tlsg *uintptr, tlsbase *[_PTHREAD_KEYS_MAX]uintptr, directCreate, directSetspecific uintptr) {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil {
		abort()
	}
	pthreadKeyCreate := cosmoDarwinResolveOrDlsym(syslib, directCreate, &pthreadKeyCreateName[0])
	pthreadSetspecific := cosmoDarwinResolveOrDlsym(syslib, directSetspecific, &pthreadSetspecificName[0])
	if pthreadKeyCreate == 0 || pthreadSetspecific == 0 {
		abort()
	}
	cosmoDarwinTLSKeyCreateFn = pthreadKeyCreate
	cosmoDarwinTLSSetspecificFn = pthreadSetspecific
	var k pthreadkey
	if g0_cosmoDarwinPthreadKeyCreate(&k, 0) != 0 {
		abort()
	}
	cosmoTLSKey = k
	const magic = 0xc476c475c47957
	if g0_cosmoDarwinPthreadSetspecific(k, magic) != 0 {
		abort()
	}
	for i, x := range tlsbase {
		if x == magic {
			*tlsg = uintptr(i * goarch.PtrSize)
			g0_cosmoDarwinPthreadSetspecific(k, 0)
			return
		}
	}
	abort()
}

//go:nosplit
func tlsinitCosmoDarwin(tlsg *uintptr, tlsbase *[_PTHREAD_KEYS_MAX]uintptr) {
	syslib := (*cosmoSyslib)(unsafe.Pointer(libc___syslib))
	if syslib == nil {
		abort()
	}
	cosmoDarwinInitTLS(tlsg, tlsbase, syslib.pthreadKeyCreate, syslib.pthreadSetspecific)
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
	cosmoDarwinInitSharedSymbols(syslib)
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
	return 8
}
