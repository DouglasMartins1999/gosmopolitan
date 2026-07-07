// Phase 3 probe: documents that syscall.SysProcAttr.Setsid/Setpgid
// are rejected by validateDarwinHostProcAttr on the Darwin-host path.
//
// The rejection is structural: posix_spawn_setflags requires a
// posix_spawnattr_t, and the ape-m1 syslib surface exposed through
// cosmoSyslib does not include posix_spawnattr_init / setflags / setpgroup.
// Until those symbols are added to the syslib and cosmoSyslib struct,
// a real implementation cannot be done in Go-only code.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "helper" {
		return
	}

	for _, tc := range []struct {
		name string
		sys  *syscall.SysProcAttr
	}{
		{"Setsid", &syscall.SysProcAttr{Setsid: true}},
		{"Setpgid=true_Pgid=0", &syscall.SysProcAttr{Setpgid: true, Pgid: 0}},
		{"Setpgid=true_Pgid=42", &syscall.SysProcAttr{Setpgid: true, Pgid: 42}},
	} {
		cmd := exec.Command(os.Args[0], "helper")
		cmd.SysProcAttr = tc.sys
		err := cmd.Start()
		if err == nil {
			cmd.Wait()
			fmt.Printf("[%s] UNEXPECTED: started without error\n", tc.name)
			continue
		}
		fmt.Printf("[%s] REJECTED: %v\n", tc.name, err)
	}
	fmt.Println("GAP: Setsid/Setpgid rejected at validateDarwinHostProcAttr (syscall/exec_cosmo_host.go).")
	fmt.Println("ROOT CAUSE: posix_spawnattr_init/setflags/setpgroup are not in the ape-m1 syslib surface (cosmoSyslib in src/runtime/sys_cosmo_arm64_tls.go).")
	fmt.Println("BLOCKED ON: ape-m1 needs to expose posix_spawnattr_init/destroy/setflags/setpgroup; cosmoSyslib struct needs new fields; cosmoDarwinInitOptionalSymbols needs dlsym resolution; and the toolchain needs a full rebuild from Go 1.24.6+ bootstrap.")
}
