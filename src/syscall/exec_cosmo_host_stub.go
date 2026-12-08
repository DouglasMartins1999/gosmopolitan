// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo && !darwin && !(openbsd && !mips64)

package syscall

// exec_unix.go consults these helpers to decide whether the cosmo port can
// hand off fork/exec to the host libc. They only exist on cosmo builds (and
// on darwin, where exec_libc2.go provides them), so stub them out elsewhere.

func cosmoDarwinPosixSpawnAvailable() bool { return false }

func forkExecDarwinHost(argv0 *byte, argv, envv []*byte, dir *byte, attr *ProcAttr, sys *SysProcAttr) (pid int, err error) {
	return 0, ENOSYS
}
