// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

import (
	"internal/abi"
	"unsafe"
)

//go:noescape
func cosmoStdcall(call *cosmoHostCall)

//go:noescape
func cosmoStdcallC(call unsafe.Pointer)

// cosmoStdcallBlocking calls a foreign function through cgocall, which enters
// a syscall (releasing the P) and runs the call on the system stack. Use it
// for calls that can block for an unbounded amount of time, such as ReadFile
// on a pipe or WaitForSingleObject. Blocking while holding a P would allow a
// handful of concurrent readers to starve the scheduler and deadlock.
func cosmoStdcallBlocking(fn stdFunction, args ...uintptr) (uintptr, uintptr) {
	if len(args) > 16 {
		throw("too many arguments to cosmoStdcallBlocking")
	}
	var argv [16]uintptr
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
	cgocall(unsafe.Pointer(abi.FuncPCABI0(cosmoStdcallC)), unsafe.Pointer(&call))
	return call.R1, call.Err
}
