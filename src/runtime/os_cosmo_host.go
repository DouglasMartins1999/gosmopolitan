// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

import (
	"internal/abi"
	"internal/goarch"
	"unsafe"
)

// These imports seed the PE import table for GOOS=cosmo binaries that
// advertise a native PE entrypoint. They are host ABI capabilities, not a
// separate GOOS=windows runtime.

//go:cgo_import_dynamic runtime._CloseHandle CloseHandle%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._CommandLineToArgvW CommandLineToArgvW%2 "shell32.dll"
//go:cgo_import_dynamic runtime._CreateThread CreateThread%6 "kernel32.dll"
//go:cgo_import_dynamic runtime._ExitProcess ExitProcess%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._ExitThread ExitThread%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._FreeEnvironmentStringsW FreeEnvironmentStringsW%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._GetCommandLineW GetCommandLineW%0 "kernel32.dll"
//go:cgo_import_dynamic runtime._GetCurrentThreadId GetCurrentThreadId%0 "kernel32.dll"
//go:cgo_import_dynamic runtime._GetEnvironmentStringsW GetEnvironmentStringsW%0 "kernel32.dll"
//go:cgo_import_dynamic runtime._GetProcAddress GetProcAddress%2 "kernel32.dll"
//go:cgo_import_dynamic runtime._GetProcessAffinityMask GetProcessAffinityMask%3 "kernel32.dll"
//go:cgo_import_dynamic runtime._GetSystemTimeAsFileTime GetSystemTimeAsFileTime%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._GetSystemInfo GetSystemInfo%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._GetStdHandle GetStdHandle%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._LoadLibraryExW LoadLibraryExW%3 "kernel32.dll"
//go:cgo_import_dynamic runtime._LocalFree LocalFree%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._ProcessPrng ProcessPrng%2 "bcryptprimitives.dll"
//go:cgo_import_dynamic runtime._QueryPerformanceCounter QueryPerformanceCounter%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._QueryPerformanceFrequency QueryPerformanceFrequency%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._Sleep Sleep%1 "kernel32.dll"
//go:cgo_import_dynamic runtime._SwitchToThread SwitchToThread%0 "kernel32.dll"
//go:cgo_import_dynamic runtime._TlsAlloc TlsAlloc%0 "kernel32.dll"
//go:cgo_import_dynamic runtime._VirtualAlloc VirtualAlloc%4 "kernel32.dll"
//go:cgo_import_dynamic runtime._VirtualFree VirtualFree%3 "kernel32.dll"
//go:cgo_import_dynamic runtime._WriteFile WriteFile%5 "kernel32.dll"

type stdFunction unsafe.Pointer

func tstart_stdcall(newm *m)

type cosmoHostCall struct {
	Fn   uintptr
	N    uintptr
	Args uintptr
	R1   uintptr
}

type cosmoHostSystemInfo struct {
	ProcessorArchitecture     uint16
	Reserved                  uint16
	PageSize                  uint32
	MinimumApplicationAddress *byte
	MaximumApplicationAddress *byte
	ActiveProcessorMask       uintptr
	NumberOfProcessors        uint32
	ProcessorType             uint32
	AllocationGranularity     uint32
	ProcessorLevel            uint16
	ProcessorRevision         uint16
}

const cosmoHostCurrentProcess = ^uintptr(0)

var (
	_CloseHandle               stdFunction
	_CreateThread              stdFunction
	_ExitProcess               stdFunction
	_ExitThread                stdFunction
	_FreeEnvironmentStringsW   stdFunction
	_GetCommandLineW           stdFunction
	_GetCurrentThreadId        stdFunction
	_GetEnvironmentStringsW    stdFunction
	_GetProcAddress            stdFunction
	_GetProcessAffinityMask    stdFunction
	_GetSystemTimeAsFileTime   stdFunction
	_GetSystemInfo             stdFunction
	_GetStdHandle              stdFunction
	_LoadLibraryExW            stdFunction
	_LocalFree                 stdFunction
	_ProcessPrng               stdFunction
	_QueryPerformanceCounter   stdFunction
	_QueryPerformanceFrequency stdFunction
	_Sleep                     stdFunction
	_SwitchToThread            stdFunction
	_TlsAlloc                  stdFunction
	_VirtualAlloc              stdFunction
	_VirtualFree               stdFunction
	_WriteFile                 stdFunction
	_CommandLineToArgvW        stdFunction
)

//go:noescape
func cosmoStdcall(call *cosmoHostCall)

//go:nosplit
//go:nowritebarrierrec
func cosmoStdcallNoG(fn stdFunction, args ...uintptr) uintptr {
	if len(args) > 8 {
		throw("too many arguments to cosmoStdcallNoG")
	}
	var argv [8]uintptr
	for i := range args {
		argv[i] = args[i]
	}
	call := cosmoHostCall{
		Fn: uintptr(unsafe.Pointer(fn)),
		N:  uintptr(len(args)),
	}
	if len(args) > 0 {
		call.Args = uintptr(abi.NoEscape(unsafe.Pointer(&argv[0])))
	}
	cosmoStdcall(&call)
	return call.R1
}

const (
	_memCommit   = 0x1000
	_memReserve  = 0x2000
	_memDecommit = 0x4000
	_memRelease  = 0x8000

	_pageNoAccess  = 0x0001
	_pageReadWrite = 0x0004

	_loadLibrarySearchSystem32 = 0x00000800
)

var (
	kernel32dll              = [...]uint16{'k', 'e', 'r', 'n', 'e', 'l', '3', '2', '.', 'd', 'l', 'l', 0}
	waitOnAddressName        = [...]byte{'W', 'a', 'i', 't', 'O', 'n', 'A', 'd', 'd', 'r', 'e', 's', 's', 0}
	wakeByAddressSingleName  = [...]byte{'W', 'a', 'k', 'e', 'B', 'y', 'A', 'd', 'd', 'r', 'e', 's', 's', 'S', 'i', 'n', 'g', 'l', 'e', 0}
	wakeByAddressAllName     = [...]byte{'W', 'a', 'k', 'e', 'B', 'y', 'A', 'd', 'd', 'r', 'e', 's', 's', 'A', 'l', 'l', 0}
	cosmoHostWaitOnAddress   stdFunction
	cosmoHostWakeAddressOne  stdFunction
	cosmoHostWakeAddressAll  stdFunction
)

func cosmoHostInitOptionalSymbols() {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return
	}
	lib := cosmoStdcallNoG(_LoadLibraryExW, uintptr(unsafe.Pointer(&kernel32dll[0])), 0, _loadLibrarySearchSystem32)
	if lib == 0 {
		return
	}
	wait := cosmoStdcallNoG(_GetProcAddress, lib, uintptr(unsafe.Pointer(&waitOnAddressName[0])))
	wakeOne := cosmoStdcallNoG(_GetProcAddress, lib, uintptr(unsafe.Pointer(&wakeByAddressSingleName[0])))
	wakeAll := cosmoStdcallNoG(_GetProcAddress, lib, uintptr(unsafe.Pointer(&wakeByAddressAllName[0])))
	if wait == 0 || wakeOne == 0 || wakeAll == 0 {
		return
	}
	cosmoHostWaitOnAddress = stdFunction(unsafe.Pointer(wait))
	cosmoHostWakeAddressOne = stdFunction(unsafe.Pointer(wakeOne))
	cosmoHostWakeAddressAll = stdFunction(unsafe.Pointer(wakeAll))
}

//go:nosplit
func cosmoHostFutexSleepFallback(addr *uint32, val uint32, ns int64) {
	tries := uintptr(1)
	if ns < 0 {
		tries = 1 << 30
	} else if ns > 0 {
		tries = uintptr(ns/1e6) + 1
	}
	for *addr == val {
		cosmoStdcallNoG(_SwitchToThread)
		tries--
		if tries == 0 {
			return
		}
	}
}

func cosmoHostSysAllocOS(n uintptr) unsafe.Pointer {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return nil
	}
	return unsafe.Pointer(cosmoStdcallNoG(_VirtualAlloc, 0, n, _memCommit|_memReserve, _pageReadWrite))
}

func cosmoHostSysUnusedOS(v unsafe.Pointer, n uintptr) bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	if cosmoStdcallNoG(_VirtualFree, uintptr(v), n, _memDecommit) == 0 {
		throw("runtime: failed to decommit pages")
	}
	return true
}

func cosmoHostSysUsedOS(v unsafe.Pointer, n uintptr) bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	p := cosmoStdcallNoG(_VirtualAlloc, uintptr(v), n, _memCommit, _pageReadWrite)
	if p != uintptr(v) {
		throw("runtime: failed to commit pages")
	}
	return true
}

func cosmoHostSysFreeOS(v unsafe.Pointer, n uintptr) bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	if cosmoStdcallNoG(_VirtualFree, uintptr(v), 0, _memRelease) == 0 {
		throw("runtime: failed to release pages")
	}
	return true
}

func cosmoHostSysFaultOS(v unsafe.Pointer, n uintptr) bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	cosmoHostSysUnusedOS(v, n)
	return true
}

func cosmoHostSysReserveOS(v unsafe.Pointer, n uintptr) (unsafe.Pointer, bool) {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return nil, false
	}
	p := unsafe.Pointer(cosmoStdcallNoG(_VirtualAlloc, uintptr(v), n, _memReserve, _pageReadWrite))
	if p != nil {
		return p, true
	}
	return unsafe.Pointer(cosmoStdcallNoG(_VirtualAlloc, 0, n, _memReserve, _pageReadWrite)), true
}

func cosmoHostSysMapOS(v unsafe.Pointer, n uintptr) bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	cosmoHostSysUsedOS(v, n)
	return true
}

func cosmoHostCPUCount() (int32, bool) {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return 0, false
	}
	var mask, sysmask uintptr
	if cosmoStdcallNoG(_GetProcessAffinityMask, cosmoHostCurrentProcess, uintptr(unsafe.Pointer(&mask)), uintptr(unsafe.Pointer(&sysmask))) != 0 {
		n := int32(0)
		for mask != 0 {
			n += int32(mask & 1)
			mask >>= 1
		}
		if n != 0 {
			return n, true
		}
	}
	return 1, true
}

func cosmoHostNewOSProc(mp *m) bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	thandle := cosmoStdcallNoG(_CreateThread, 0, 0, cosmoHostThreadStart(), uintptr(unsafe.Pointer(mp)), 0, 0)
	if thandle == 0 {
		print("runtime: failed to create new OS thread on Windows host\n")
		throw("newosproc")
	}
	cosmoStdcallNoG(_CloseHandle, thandle)
	return true
}

//go:nosplit
func cosmoHostFutexSleep(addr *uint32, val uint32, ns int64) bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	if ns == 0 {
		return true
	}
	wait := cosmoHostWaitOnAddress
	if wait == nil {
		cosmoHostFutexSleepFallback(addr, val, ns)
		return true
	}
	timeout := uintptr(0xffffffff)
	if ns >= 0 {
		timeout = uintptr(ns / 1e6)
		if timeout == 0 {
			timeout = 1
		}
	}
	for *addr == val {
		r := cosmoStdcallNoG(wait, uintptr(unsafe.Pointer(addr)), uintptr(unsafe.Pointer(&val)), 4, timeout)
		if r == 0 {
			return true
		}
	}
	return true
}

//go:nosplit
func cosmoHostFutexWake(addr *uint32, cnt uint32) bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	if cnt == 1 {
		if wake := cosmoHostWakeAddressOne; wake != nil {
			cosmoStdcallNoG(wake, uintptr(unsafe.Pointer(addr)))
		}
		return true
	}
	if wake := cosmoHostWakeAddressAll; wake != nil {
		cosmoStdcallNoG(wake, uintptr(unsafe.Pointer(addr)))
	}
	return true
}

func cosmoHostMInit() bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	getg().m.procid = uint64(cosmoStdcallNoG(_GetCurrentThreadId))
	return true
}

func cosmoHostPageSize() (uintptr, bool) {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return 0, false
	}
	return 4096, true
}

func cosmoHostReadRandom(r []byte) (int, bool) {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return 0, false
	}
	if len(r) == 0 {
		return 0, true
	}
	if cosmoStdcallNoG(_ProcessPrng, uintptr(unsafe.Pointer(&r[0])), uintptr(len(r)))&0xff != 0 {
		return len(r), true
	}
	return 0, true
}

func cosmoHostGoargs() bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	cmd := (*uint16)(unsafe.Pointer(cosmoStdcallNoG(_GetCommandLineW)))
	if cmd == nil {
		argslice = nil
		return true
	}
	argslice = cosmoHostCommandLineToArgv(gostringw(cmd))
	argc = int32(len(argslice))
	return true
}

func cosmoHostAppendBackslashes(b []byte, n int) []byte {
	for ; n > 0; n-- {
		b = append(b, '\\')
	}
	return b
}

func cosmoHostReadNextArg(cmd string) (arg []byte, rest string) {
	var b []byte
	var inquote bool
	var nslash int
	for ; len(cmd) > 0; cmd = cmd[1:] {
		c := cmd[0]
		switch c {
		case ' ', '\t':
			if !inquote {
				return cosmoHostAppendBackslashes(b, nslash), cmd[1:]
			}
		case '"':
			b = cosmoHostAppendBackslashes(b, nslash/2)
			if nslash%2 == 0 {
				if inquote && len(cmd) > 1 && cmd[1] == '"' {
					b = append(b, c)
					cmd = cmd[1:]
				}
				inquote = !inquote
			} else {
				b = append(b, c)
			}
			nslash = 0
			continue
		case '\\':
			nslash++
			continue
		}
		b = cosmoHostAppendBackslashes(b, nslash)
		nslash = 0
		b = append(b, c)
	}
	return cosmoHostAppendBackslashes(b, nslash), ""
}

func cosmoHostCommandLineToArgv(cmd string) []string {
	var args []string
	for len(cmd) > 0 {
		if cmd[0] == ' ' || cmd[0] == '\t' {
			cmd = cmd[1:]
			continue
		}
		var arg []byte
		arg, cmd = cosmoHostReadNextArg(cmd)
		args = append(args, string(arg))
	}
	return args
}

func cosmoHostGoenvs() bool {
	if !cosmoHostABIAvailable() || !cosmoIsWindows() {
		return false
	}
	strings := unsafe.Pointer(cosmoStdcallNoG(_GetEnvironmentStringsW))
	if strings == nil {
		envs = nil
		return true
	}
	p := (*[1 << 24]uint16)(strings)[:]
	n := 0
	for from, i := 0, 0; ; i++ {
		if p[i] == 0 {
			if i == from {
				break
			}
			from = i + 1
			n++
		}
	}
	envs = make([]string, n)
	for i := range envs {
		envs[i] = gostringw(&p[0])
		for p[0] != 0 {
			p = p[1:]
		}
		p = p[1:]
	}
	// FreeEnvironmentStringsW currently reports heap corruption under the
	// embedded PE bootstrap. Keep the startup environment block alive until the
	// Windows handoff is mature enough to prove ownership and heap provenance.
	return true
}

func cosmoHostABIAvailable() bool {
	return goarch.ArchFamily == goarch.AMD64
}

func cosmoHostThreadStart() uintptr
