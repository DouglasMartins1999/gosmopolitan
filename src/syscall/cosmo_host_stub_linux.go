// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo && linux

package syscall

// The cosmo port routes a handful of *at() operations through the host libc
// when the APE is running on Darwin. Internal packages such as
// internal/syscall/unix consult CosmoDarwinHost before taking that path. Real
// Linux builds never do, so report false and stub the libc-only entry points.

func CosmoDarwinHost() bool { return false }

func UnlinkatFlags(dirfd int, path string, flags int) error { return ENOSYS }

func Readlinkat(dirfd int, path string, buf []byte) (int, error) { return 0, ENOSYS }

func Linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
	return ENOSYS
}

func Symlinkat(oldpath string, newdirfd int, newpath string) error { return ENOSYS }
