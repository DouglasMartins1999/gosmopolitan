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
	handle, status := p.handleTransientAcquire()
	switch status {
	case statusDone:
		return nil, NewSyscallError("wait", syscall.ECHILD)
	case statusReleased:
		return nil, syscall.EINVAL
	}
	defer p.handleTransientRelease()

	code, err := syscall.CosmoHostWaitProcess(handle)
	if err != nil {
		return nil, err
	}
	waitStatus := syscall.CosmoHostWaitStatus(p.Pid, code)
	p.doRelease(statusReleased)
	return &ProcessState{
		pid:    p.Pid,
		status: waitStatus,
		rusage: &syscall.Rusage{},
	}, nil
}

func (p *Process) pidfdSendSignal(s syscall.Signal) error {
	handle, status := p.handleTransientAcquire()
	switch status {
	case statusDone:
		return ErrProcessDone
	case statusReleased:
		return errProcessReleased
	}
	defer p.handleTransientRelease()
	if s == syscall.Signal(0) {
		return nil
	}
	return syscall.CosmoHostTerminateProcess(handle, uint32(s))
}
