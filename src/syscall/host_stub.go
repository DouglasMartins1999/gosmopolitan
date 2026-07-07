// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo

package syscall

func cosmoHostSetNonblockSocket(fd int, nonblocking bool) (Errno, bool) {
	return 0, false
}

func cosmoHostStartProcess(argv0 string, argv []string, attr *ProcAttr) (int, uintptr, Errno, bool) {
	return 0, 0, 0, false
}

func CosmoHostWindows() bool {
	return false
}
