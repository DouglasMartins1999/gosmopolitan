//go:build cosmo

package os

import "syscall"

func hostShouldSkipKqueueForRegularFile() bool {
	return syscall.CosmoDarwinHost()
}

func hostIsDarwinKqueue() bool {
	return syscall.CosmoDarwinHost()
}
