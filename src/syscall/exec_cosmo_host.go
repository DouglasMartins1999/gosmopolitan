// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	errorspkg "errors"
	"unsafe"
)

func validateDarwinHostProcAttr(attr *ProcAttr, sys *SysProcAttr) error {
	switch {
	case sys == nil:
		return nil
	case sys.Chroot != "":
		return errorspkg.New("syscall: Chroot not supported on Darwin host")
	case sys.Credential != nil:
		return errorspkg.New("syscall: Credential not supported on Darwin host")
	case sys.Ptrace:
		return errorspkg.New("syscall: Ptrace not supported on Darwin host")
	case sys.Setsid:
		return errorspkg.New("syscall: Setsid not supported on Darwin host")
	case sys.Setpgid:
		return errorspkg.New("syscall: Setpgid not supported on Darwin host")
	case sys.Setctty:
		return errorspkg.New("syscall: Setctty not supported on Darwin host")
	case sys.Noctty:
		return errorspkg.New("syscall: Noctty not supported on Darwin host")
	case sys.Foreground:
		return errorspkg.New("syscall: Foreground not supported on Darwin host")
	case sys.Pgid != 0:
		return errorspkg.New("syscall: Pgid not supported on Darwin host")
	case sys.Pdeathsig != 0:
		return errorspkg.New("syscall: Pdeathsig not supported on Darwin host")
	case sys.Cloneflags != 0:
		return errorspkg.New("syscall: Cloneflags not supported on Darwin host")
	case sys.Unshareflags != 0:
		return errorspkg.New("syscall: Unshareflags not supported on Darwin host")
	case len(sys.UidMappings) != 0:
		return errorspkg.New("syscall: UidMappings not supported on Darwin host")
	case len(sys.GidMappings) != 0:
		return errorspkg.New("syscall: GidMappings not supported on Darwin host")
	case sys.GidMappingsEnableSetgroups:
		return errorspkg.New("syscall: GidMappingsEnableSetgroups not supported on Darwin host")
	case len(sys.AmbientCaps) != 0:
		return errorspkg.New("syscall: AmbientCaps not supported on Darwin host")
	case sys.UseCgroupFD || sys.CgroupFD != 0:
		return errorspkg.New("syscall: cgroup attributes not supported on Darwin host")
	case sys.PidFD != nil:
		return errorspkg.New("syscall: PidFD not supported on Darwin host")
	default:
		_ = attr
		return nil
	}
}

func forkExecDarwinHost(argv0 *byte, argv, envv []*byte, dir *byte, attr *ProcAttr, sys *SysProcAttr) (pid int, err error) {
	if err := validateDarwinHostProcAttr(attr, sys); err != nil {
		return 0, err
	}
	if !cosmoDarwinPosixSpawnAvailable() {
		return 0, ENOSYS
	}

	acquireForkLock()
	defer releaseForkLock()

	initDarwinHostSymbols()

	var actions darwinSpawnFileActions
	if errno := darwinSpawnFileActionsInit(&actions); errno != 0 {
		return 0, errno
	}
	defer darwinSpawnFileActionsDestroy(&actions)

	var dirErr error
	if dir != nil {
		if errno := darwinSpawnFileActionsAddchdirNP(&actions, dir); errno != 0 {
			if errno == ENOSYS {
				dirErr = errorspkg.New("syscall: Dir requires posix_spawn_file_actions_addchdir_np on Darwin host")
			} else {
				dirErr = errno
			}
		}
		if dirErr != nil {
			return 0, dirErr
		}
	}

	fd := make([]int, len(attr.Files))
	temp := make([]int, 0, len(attr.Files))
	minfd := len(attr.Files)
	if minfd < 3 {
		minfd = 3
	}
	for i, ufd := range attr.Files {
		if ufd == ^uintptr(0) {
			fd[i] = -1
			continue
		}
		fd[i] = int(ufd)
		if fd[i] < 0 {
			return 0, EBADF
		}
		if fd[i] <= i {
			nfd, err := Fcntl(fd[i], F_DUPFD, minfd)
			if err != nil {
				return 0, err
			}
			CloseOnExec(nfd)
			fd[i] = nfd
			temp = append(temp, nfd)
			minfd = nfd + 1
		}
	}
	defer func() {
		for _, nfd := range temp {
			Close(nfd)
		}
	}()

	for i, nfd := range fd {
		if nfd < 0 {
			if errno := darwinSpawnFileActionsAddclose(&actions, i); errno != 0 {
				return 0, errno
			}
			continue
		}
		if errno := darwinSpawnFileActionsAdddup2(&actions, nfd, i); errno != 0 {
			return 0, errno
		}
	}
	for i := len(attr.Files); i < 3; i++ {
		if errno := darwinSpawnFileActionsAddclose(&actions, i); errno != 0 {
			return 0, errno
		}
	}

	var pid32 int32
	if errno := darwinPosixSpawn(
		&pid32,
		argv0,
		&actions,
		(**byte)(unsafe.Pointer(&argv[0])),
		(**byte)(unsafe.Pointer(&envv[0])),
	); errno != 0 {
		return 0, errno
	}
	return int(pid32), nil
}
