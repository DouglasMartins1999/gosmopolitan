//go:build cosmo

package os

import "syscall"

// Cosmopolitan does not use pidfd process handles.

func (ph *processHandle) closeHandle() {
	_ = syscall.CosmoHostCloseProcessHandle(ph.handle)
}
