// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo && linux && !(arm64 || loong64 || mips64 || mips64le)

package syscall

// The cosmo port defines Fstatat for its host-libc path. Archictures that do
// not already provide their own wrapper get this inert fallback so that
// internal/syscall/unix compiles for real Linux.

func Fstatat(fd int, path string, stat *Stat_t, flags int) error { return ENOSYS }
