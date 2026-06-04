//go:build cosmo

package main

import (
	"path/filepath"
	"syscall"
)

func accessAt(_ int, dir, name string) error {
	return syscall.Faccessat(syscall.AT_FDCWD, filepath.Join(dir, name), 0, 0)
}

func openAt(dirfd int, _ string, name string, flags int, perm uint32) (int, error) {
	return syscall.Openat(dirfd, name, flags, perm)
}

func statAt(dirfd int, _ string, name string, st *syscall.Stat_t) error {
	return syscall.Fstatat(dirfd, name, st, 0)
}
