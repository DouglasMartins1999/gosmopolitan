// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && !amd64

package runtime

// cosmoStdcall is only implemented for the amd64 PE host ABI today. The
// higher-level host shims gate Windows use on amd64, but linknamed helpers
// still need a definition on other cosmo ports.
func cosmoStdcall(call *cosmoHostCall) {
	call.R1 = 0
}

// cosmoStdcallBlocking has no host ABI to call on !amd64; keep the symbol for
// the syscall package's linkname.
func cosmoStdcallBlocking(fn stdFunction, args ...uintptr) (uintptr, uintptr) {
	return cosmoStdcallNoGErr(fn, args...)
}
