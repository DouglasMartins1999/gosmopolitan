//go:build cosmo

package os

import "syscall"

// Cosmopolitan does not support pidfd.

func ensurePidfd(sysAttr *syscall.SysProcAttr) (*syscall.SysProcAttr, bool) {
	return sysAttr, false
}

func getPidfd(sysAttr *syscall.SysProcAttr, needDup bool) (uintptr, bool) {
	return 0, false
}

func pidfdFind(pid int) (uintptr, error) {
	return 0, syscall.ENOSYS
}

func (p *Process) pidfdWait() (*ProcessState, error) {
	return nil, syscall.ENOSYS
}

func (p *Process) pidfdSendSignal(s syscall.Signal) error {
	return syscall.ENOSYS
}
