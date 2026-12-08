// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package ld

// The cosmo syscall package does not expose Fallocate. The linker tolerates
// errNoFallocate (see OutBuf.Mmap) and falls back to Truncate+Mmap, so report
// the operation as unsupported.
func (out *OutBuf) fallocate(size uint64) error {
	return errNoFallocate
}
