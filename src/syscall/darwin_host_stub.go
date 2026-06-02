// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && !arm64

package syscall

func cosmoDarwinCall2(fn, a1, a2 uintptr) uintptr {
	return 0
}

func cosmoDarwinCall3(fn, a1, a2, a3 uintptr) uintptr {
	return 0
}

func cosmoDarwinCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr {
	return 0
}

func cosmoDarwinPosixSpawnAvailable() bool {
	return false
}

func ExecutablePathDarwinHost() (string, error) {
	return "", ENOSYS
}
