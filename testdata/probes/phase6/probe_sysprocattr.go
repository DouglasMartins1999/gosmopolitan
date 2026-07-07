// Phase 6 probe: SysProcAttr advanced features on Darwin APE
//
// Tests which SysProcAttr features work and which are blocked
// on Darwin-host via posix_spawn.
//
// This is critical for: daemon processes, privilege dropping,
// process groups, session management, and container-like isolation.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "helper" {
		return
	}

	var failures, blocks, passes int

	tests := []struct {
		name string
		sys  *syscall.SysProcAttr
	}{
		{"Setsid", &syscall.SysProcAttr{Setsid: true}},
		{"Setpgid=true_Pgid=0", &syscall.SysProcAttr{Setpgid: true, Pgid: 0}},
		{"Setpgid=true_Pgid=42", &syscall.SysProcAttr{Setpgid: true, Pgid: 42}},
		{"Pdeathsig", &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}},
		{"Foreground", &syscall.SysProcAttr{Foreground: true}},
		{"Credential (Uid=0)", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 0}}},
		{"Credential (Uid=501)", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 501}}},
		{"Noctty", &syscall.SysProcAttr{Noctty: true}},
		{"Ctty=0", &syscall.SysProcAttr{Ctty: 0}},
		{"Chroot=/tmp", &syscall.SysProcAttr{Chroot: "/tmp"}},
	}

	for _, tc := range tests {
		cmd := exec.Command(os.Args[0], "helper")
		cmd.SysProcAttr = tc.sys
		err := cmd.Start()
		if err == nil {
			cmd.Wait()
			fmt.Printf("[%-25s] PASS\n", tc.name)
			passes++
		} else {
			if isExpectedLinuxOutcome(tc.name, err) {
				fmt.Printf("[%-25s] EXPECTED: %v\n", tc.name, err)
				passes++
				time.Sleep(10 * time.Millisecond)
				continue
			}
			if tc.name == "Setpgid=true_Pgid=42" && isExpectedSetpgidPgidErr(err) {
				fmt.Printf("[%-25s] EXPECTED: %v\n", tc.name, err)
				passes++
				time.Sleep(10 * time.Millisecond)
				continue
			}
			// Check if it's a known "blocked" error from validateDarwinHostProcAttr
			if isBlockedError(err) {
				fmt.Printf("[%-25s] BLOCKED: %v\n", tc.name, err)
				blocks++
			} else {
				fmt.Printf("[%-25s] FAIL: %v\n", tc.name, err)
				failures++
			}
		}
		// Small delay to avoid overwhelming the system
		time.Sleep(10 * time.Millisecond)
	}

	fmt.Printf("\n%d pass, %d blocked, %d fail\n", passes, blocks, failures)

	if failures > 0 {
		fmt.Println("\nGAP: Some SysProcAttr features fail unexpectedly (not just blocked).")
		os.Exit(1)
	}

	if blocks > 0 {
		fmt.Println("\nNOTE: Some SysProcAttr features are intentionally blocked on Darwin APE.")
		fmt.Println("This is expected because posix_spawnattr_setflags/setpgroup are not")
		fmt.Println("exposed in the ape-m1 syslib surface.")
	}
}

func hostIsLinux() bool {
	var uts syscall.Utsname
	if err := syscall.Uname(&uts); err != nil {
		return false
	}
	return uts.Sysname[0] == 'L'
}

func isExpectedLinuxOutcome(name string, err error) bool {
	if runtime.GOOS != "cosmo" || !hostIsLinux() || err == nil {
		return false
	}
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		return false
	}
	switch name {
	case "Credential (Uid=0)", "Credential (Uid=501)", "Chroot=/tmp":
		return errors.Is(pathErr.Err, syscall.EPERM)
	case "Noctty":
		return errors.Is(pathErr.Err, syscall.ENOTTY)
	default:
		return false
	}
}

func isBlockedError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	blockedMsgs := []string{
		"Setsid not supported",
		"Setpgid not supported",
		"Pdeathsig not supported",
		"Foreground not supported",
		"Credential not supported",
		"Noctty not supported",
		"Ctty not supported",
		"Chroot not supported",
	}
	for _, msg := range blockedMsgs {
		if contains(errStr, msg) {
			return true
		}
	}
	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func isExpectedSetpgidPgidErr(err error) bool {
	if err == nil {
		return false
	}
	return contains(err.Error(), "operation not permitted")
}
