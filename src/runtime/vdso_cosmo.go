// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

import _ "unsafe"

// Cosmopolitan does not use VDSO. These symbols are defined as zero
// so that assembly code that references them (e.g. time_linux_amd64.s)
// can link. The fallback paths use raw syscalls instead.

const _EI_NIDENT = 16

// vdsoArrayMax is the byte-size of a maximally sized array on this architecture.
const vdsoArrayMax = 1<<50 - 1

// These are accessed from assembly (time_linux_amd64.s).
// Set to 0 so the assembly falls back to raw syscalls.
//
//go:linkname vdsoGettimeofdaySym
var vdsoGettimeofdaySym uintptr

//go:linkname vdsoClockgettimeSym
var vdsoClockgettimeSym uintptr

//go:linkname vdsoGetrandomSym
var vdsoGetrandomSym uintptr

// inVDSOPage reports whether PC is on the VDSO page.
// Cosmopolitan does not use VDSO, so this is always false.
//
//go:nosplit
func inVDSOPage(pc uintptr) bool {
	return false
}
