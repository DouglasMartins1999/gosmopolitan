//go:build cosmo

package syscall_test

import (
	"strings"
	"syscall"
	"testing"
)

func TestValidateDarwinHostProcAttr(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if err := syscall.ValidateDarwinHostProcAttrForTest(&syscall.ProcAttr{}, nil); err != nil {
			t.Fatalf("validateDarwinHostProcAttr(nil) = %v, want nil", err)
		}
	})

	t.Run("supported basic", func(t *testing.T) {
		attr := &syscall.ProcAttr{Files: []uintptr{0, 1, 2}}
		sys := &syscall.SysProcAttr{}
		if err := syscall.ValidateDarwinHostProcAttrForTest(attr, sys); err != nil {
			t.Fatalf("validateDarwinHostProcAttr(basic) = %v, want nil", err)
		}
	})

	tests := []struct {
		name string
		sys  *syscall.SysProcAttr
	}{
		{name: "chroot", sys: &syscall.SysProcAttr{Chroot: "/tmp"}},
		{name: "credential", sys: &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 1, Gid: 2}}},
		{name: "ptrace", sys: &syscall.SysProcAttr{Ptrace: true}},
		{name: "setpgid", sys: &syscall.SysProcAttr{Setpgid: true}},
		{name: "setctty", sys: &syscall.SysProcAttr{Setctty: true}},
		{name: "noctty", sys: &syscall.SysProcAttr{Noctty: true}},
		{name: "foreground", sys: &syscall.SysProcAttr{Foreground: true}},
		{name: "pgid", sys: &syscall.SysProcAttr{Pgid: 123}},
		{name: "pdeathsig", sys: &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}},
		{name: "cloneflags", sys: &syscall.SysProcAttr{Cloneflags: 1}},
		{name: "unshareflags", sys: &syscall.SysProcAttr{Unshareflags: 1}},
		{name: "uidmappings", sys: &syscall.SysProcAttr{UidMappings: []syscall.SysProcIDMap{{ContainerID: 1, HostID: 2, Size: 3}}}},
		{name: "gidmappings", sys: &syscall.SysProcAttr{GidMappings: []syscall.SysProcIDMap{{ContainerID: 1, HostID: 2, Size: 3}}}},
		{name: "gidsetgroups", sys: &syscall.SysProcAttr{GidMappingsEnableSetgroups: true}},
		{name: "ambientcaps", sys: &syscall.SysProcAttr{AmbientCaps: []uintptr{1}}},
		{name: "cgroup", sys: &syscall.SysProcAttr{UseCgroupFD: true, CgroupFD: 3}},
		{name: "pidfd", sys: &syscall.SysProcAttr{PidFD: new(int)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := syscall.ValidateDarwinHostProcAttrForTest(&syscall.ProcAttr{}, tt.sys); err == nil {
				t.Fatalf("validateDarwinHostProcAttr(%s) = nil, want error", tt.name)
			}
		})
	}
}

func TestValidateDarwinHostProcAttrSetsid(t *testing.T) {
	// Setsid is supported through posix_spawnattr_setflags +
	// POSIX_SPAWN_SETSID when the host exports those symbols; otherwise the
	// option must still be rejected instead of being silently ignored.
	err := syscall.ValidateDarwinHostProcAttrForTest(&syscall.ProcAttr{}, &syscall.SysProcAttr{Setsid: true})
	if err != nil && !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("validateDarwinHostProcAttr(setsid) = %v", err)
	}
}

func TestDarwinErrnoToCosmo(t *testing.T) {
	tests := []struct {
		name string
		in   syscall.Errno
		want syscall.Errno
	}{
		{name: "eagain", in: 35, want: syscall.EAGAIN},
		{name: "einprogress", in: 36, want: syscall.EINPROGRESS},
		{name: "econnaborted", in: 53, want: syscall.ECONNABORTED},
		{name: "econnreset", in: 54, want: syscall.ECONNRESET},
		{name: "enotconn", in: 57, want: syscall.ENOTCONN},
		{name: "unchanged", in: 1234, want: 1234},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := syscall.DarwinErrnoToCosmoForTest(tt.in); got != tt.want {
				t.Fatalf("darwinErrnoToCosmo(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestDarwinSignalFromCosmo(t *testing.T) {
	tests := []struct {
		name string
		in   syscall.Signal
		want syscall.Signal
	}{
		{name: "same SIGKILL", in: syscall.SIGKILL, want: 9},
		{name: "sigcont", in: syscall.SIGCONT, want: 19},
		{name: "sigtstp", in: syscall.SIGTSTP, want: 18},
		{name: "sigusr1", in: syscall.SIGUSR1, want: 30},
		{name: "sigusr2", in: syscall.SIGUSR2, want: 31},
		{name: "sigchld", in: syscall.SIGCHLD, want: 20},
		{name: "sigurg", in: syscall.SIGURG, want: 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := syscall.DarwinSignalFromCosmoForTest(tt.in); got != tt.want {
				t.Fatalf("darwinSignalFromCosmo(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
