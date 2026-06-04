//go:build darwin

package main

import (
	"path/filepath"
	"syscall"
)

func accessAt(_ int, dir, name string) error {
	return syscall.Access(filepath.Join(dir, name), 0)
}

func openAt(_ int, dir, name string, flags int, perm uint32) (int, error) {
	return syscall.Open(filepath.Join(dir, name), flags, perm)
}

func statAt(_ int, dir, name string, st *syscall.Stat_t) error {
	return syscall.Stat(filepath.Join(dir, name), st)
}
