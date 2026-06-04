// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	errorspkg "errors"
	"unsafe"
)

func darwinHostCString(p *byte) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + uintptr(n))) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func darwinHostResolvePath(path *byte, dir *byte) string {
	name := darwinHostCString(path)
	if name == "" {
		return ""
	}
	if len(name) > 0 && name[0] == '/' {
		return name
	}
	base := darwinHostCString(dir)
	if base == "" {
		return name
	}
	if base[len(base)-1] == '/' {
		return base + name
	}
	return base + "/" + name
}

// findAPELoader locates the APE loader binary for Darwin host.
// It checks common locations relative to the Go toolchain.
func findAPELoader() string {
	// Check GOROOT/bin/ape-loader first
	if goroot := getGOROOT(); goroot != "" {
		candidate := goroot + "/bin/ape-loader"
		if fd, err := Open(candidate, O_RDONLY, 0); err == nil {
			Close(fd)
			return candidate
		}
	}
	// Check PATH for ape-loader
	// This is a simple check - in production we'd use a more robust lookup
	return ""
}

func getGOROOT() string {
	// Try to read GOROOT from /proc/self/environ or similar
	// For now, return empty - the loader should be in PATH or GOROOT/bin
	return ""
}

func darwinHostIsAPE(path *byte, dir *byte) bool {
	name := darwinHostResolvePath(path, dir)
	if name == "" {
		return false
	}
	fd, err := Open(name, O_RDONLY, 0)
	if err != nil {
		return false
	}
	defer Close(fd)

	var hdr [8]byte
	n, err := Read(fd, hdr[:])
	if err != nil || n < len(hdr) {
		return false
	}
	switch string(hdr[:]) {
	case "MZqFpD='", "jartsr='", "APEDBG='":
		return true
	default:
		return false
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

	var dirErr error
	if dir != nil && darwinSpawnReqFn == 0 && darwinPosixSpawnAddchdirNPFn == 0 {
		dirErr = errorspkg.New("syscall: Dir requires posix_spawn_file_actions_addchdir_np on Darwin host")
	}
	if dirErr != nil {
		return 0, dirErr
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
	if darwinHostIsAPE(argv0, dir) {
		// APE binaries can't be executed directly on Darwin.
		// Use the APE loader specified by GOSMOPOLITAN_APE_LOADER env var.
		apeLoader, _ := Getenv("GOSMOPOLITAN_APE_LOADER")
		if apeLoader == "" {
			return 0, errorspkg.New("syscall: APE loader not found. Set GOSMOPOLITAN_APE_LOADER env var")
		}
		loaderPath, err := BytePtrFromString(apeLoader)
		if err != nil {
			return 0, err
		}
		loaderArgv := make([]*byte, len(argv)+1)
		loaderArgv[0] = loaderPath
		loaderArgv[1] = argv0
		copy(loaderArgv[2:], argv[1:])
		spawnPath = loaderPath
		spawnArgv = loaderArgv
	}

	var pid32 int32
	if darwinHostSymbolUsable(darwinSpawnReqFn) {
		cfds := make([]_C_int, len(fd))
		for i, nfd := range fd {
			cfds[i] = _C_int(nfd)
		}
		req := darwinSpawnReq{
			pid:  uintptr(unsafe.Pointer(&pid32)),
			path: uintptr(unsafe.Pointer(spawnPath)),
			fds:  uintptr(unsafe.Pointer(&cfds[0])),
			nfds: uintptr(len(fd)),
			dir:  uintptr(unsafe.Pointer(dir)),
			argv: uintptr(unsafe.Pointer(&spawnArgv[0])),
			envp: uintptr(unsafe.Pointer(&envv[0])),
		}
		if errno := darwinSpawnReqCall(&req); errno != 0 {
			return 0, errno
		}
		return int(pid32), nil
	}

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

	if errno := darwinPosixSpawn(
		&pid32,
		spawnPath,
		actions,
		(**byte)(unsafe.Pointer(&spawnArgv[0])),
		(**byte)(unsafe.Pointer(&envv[0])),
	); errno != 0 {
		return 0, errno
	}
	return int(pid32), nil
}
