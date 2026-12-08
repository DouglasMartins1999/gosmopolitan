//go:build cosmo

package os

import "syscall"

func hostShouldSkipKqueueForRegularFile() bool {
	// The Windows host has no kqueue; its netpoll is an IOCP emulation that
	// only understands sockets, so regular files must not be registered with
	// the poller. Skipping this test left every file "pollable", which made
	// os.newFile issue a raw Linux fcntl(2) — fatal under x64 emulation on
	// Windows ARM64 (xtajit fail-fasts with c0000409).
	if syscall.CosmoHostWindows() {
		return true
	}
	return syscall.CosmoDarwinHost()
}

func hostIsDarwinKqueue() bool {
	return syscall.CosmoDarwinHost()
}
