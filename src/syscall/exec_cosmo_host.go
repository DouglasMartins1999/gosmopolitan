// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	errorspkg "errors"
	"unsafe"
)

const (
	darwinPOSIXSpawnSetpgroup      = 0x0002
	darwinPOSIXSpawnSetsid         = 0x0400
	darwinPOSIXSpawnCloexecDefault = 0x4000
)

func cosmoHostExecAPE(path *byte, argv, envv []*byte) error {
	shPath, err := BytePtrFromString("/bin/sh")
	if err != nil {
		return err
	}
	shArgv := make([]*byte, len(argv)+1)
	shArgv[0] = shPath
	shArgv[1] = path
	copy(shArgv[2:], argv[1:])
	return execveLibc(shPath, &shArgv[0], &envv[0])
}

func init() {
	execOverride = func(path *byte, argv, envv []*byte) error {
		if !cosmoHostIsAPE(path, nil) {
			return ENOEXEC
		}
		return cosmoHostExecAPE(path, argv, envv)
	}
}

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
		if !darwinHostSupportsSpawnAttrFlags() {
			return errorspkg.New("syscall: Setsid not supported on Darwin host")
		}
		return nil
	case sys.Setpgid || sys.Pgid != 0:
		if !darwinHostSupportsSpawnAttrFlags() {
			return errorspkg.New("syscall: Setpgid/Pgid not supported on Darwin host")
		}
		return nil
	case sys.Setctty:
		return errorspkg.New("syscall: Setctty not supported on Darwin host")
	case sys.Noctty:
		return errorspkg.New("syscall: Noctty not supported on Darwin host")
	case sys.Foreground:
		return errorspkg.New("syscall: Foreground not supported on Darwin host")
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

	if dir != nil && !darwinHostSymbolUsable(darwinPosixSpawnAddchdirNPFn) {
		return 0, errorspkg.New("syscall: Dir requires posix_spawn_file_actions_addchdir_np on Darwin host")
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
		nfd, err := Fcntl(fd[i], F_DUPFD, minfd)
		if err != nil {
			return 0, err
		}
		fd[i] = nfd
		temp = append(temp, nfd)
		minfd = nfd + 1
	}
	defer func() {
		for _, nfd := range temp {
			Close(nfd)
		}
	}()
	spawnPath := argv0
	spawnArgv := argv
	if cosmoHostIsAPE(argv0, dir) {
		// APE binaries on Darwin arm64 have an embedded loader in their
		// shell script header. Use /bin/sh to run the shell script, which
		// extracts and executes the embedded loader.
		shPath, err := BytePtrFromString("/bin/sh")
		if err != nil {
			return 0, err
		}
		shArgv := make([]*byte, len(argv)+1)
		shArgv[0] = shPath
		shArgv[1] = argv0
		copy(shArgv[2:], argv[1:])
		spawnPath = shPath
		spawnArgv = shArgv
	}

	var pid32 int32

	actionsBuf := make([]byte, darwinPosixSpawnActionsSize)
	actions := unsafe.Pointer(&actionsBuf[0])
	if errno := darwinSpawnFileActionsInit(actions); errno != 0 {
		return 0, errno
	}
	defer darwinSpawnFileActionsDestroy(actions)

	if dir != nil {
		if errno := darwinSpawnFileActionsAddchdirNP(actions, dir); errno != 0 {
			if errno == ENOSYS {
				return 0, errorspkg.New("syscall: Dir requires posix_spawn_file_actions_addchdir_np on Darwin host")
			}
			return 0, errno
		}
	}

	for i, nfd := range fd {
		if nfd < 0 {
			if errno := darwinSpawnFileActionsAddclose(actions, i); errno != 0 {
				return 0, errno
			}
			continue
		}
		if errno := darwinSpawnFileActionsAdddup2(actions, nfd, i); errno != 0 {
			return 0, errno
		}
	}
	for i := len(attr.Files); i < 3; i++ {
		if errno := darwinSpawnFileActionsAddclose(actions, i); errno != 0 {
			return 0, errno
		}
	}

	var spawnAttr unsafe.Pointer
	needSetpgid := sys != nil && (sys.Setpgid || sys.Pgid != 0)
	needSetsid := sys != nil && sys.Setsid
	if darwinHostSupportsSpawnAttrFlags() {
		// macOS does not implement close-on-exec for posix_spawn: descriptors
		// marked FD_CLOEXEC leak into the child (only fork/exec honours the
		// flag). POSIX_SPAWN_CLOEXEC_DEFAULT is the documented escape hatch:
		// it closes every descriptor above stderr that is not mentioned in the
		// file actions. Without it a spawned child inherits the runtime's
		// epoll/kqueue/pipe descriptors and keeps them open, which deadlocks
		// any parent that waits for EOF on those pipes.
		if needSetpgid && !darwinHostSymbolUsable(darwinPosixSpawnAttrSetpgroupFn) {
			return 0, errorspkg.New("syscall: Setpgid/Pgid not supported on Darwin host")
		}
		attrBuf := make([]byte, darwinPosixSpawnAttrSize)
		spawnAttr = unsafe.Pointer(&attrBuf[0])
		if errno := darwinSpawnAttrInit(spawnAttr); errno != 0 {
			return 0, errno
		}
		defer darwinSpawnAttrDestroy(spawnAttr)
		flags := int16(darwinPOSIXSpawnCloexecDefault)
		if needSetpgid {
			flags |= darwinPOSIXSpawnSetpgroup
		}
		if needSetsid {
			flags |= darwinPOSIXSpawnSetsid
		}
		if errno := darwinSpawnAttrSetflags(spawnAttr, flags); errno != 0 {
			return 0, errno
		}
		if needSetpgid {
			if errno := darwinSpawnAttrSetpgroup(spawnAttr, int32(sys.Pgid)); errno != 0 {
				return 0, errno
			}
		}
	} else if needSetpgid || needSetsid {
		return 0, errorspkg.New("syscall: Setpgid/Setsid not supported on Darwin host")
	}
	var errno Errno
	if spawnAttr != nil {
		errno = darwinPosixSpawnWithAttr(
			&pid32,
			spawnPath,
			actions,
			spawnAttr,
			(**byte)(unsafe.Pointer(&spawnArgv[0])),
			(**byte)(unsafe.Pointer(&envv[0])),
		)
	} else {
		errno = darwinPosixSpawn(
			&pid32,
			spawnPath,
			actions,
			(**byte)(unsafe.Pointer(&spawnArgv[0])),
			(**byte)(unsafe.Pointer(&envv[0])),
		)
	}
	if errno != 0 {
		return 0, errno
	}
	return int(pid32), nil
}
