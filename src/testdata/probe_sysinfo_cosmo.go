//go:build cosmo

package main

import (
	"fmt"
	"os"
	"syscall"
)

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func main() {
	var info syscall.Sysinfo_t
	if err := syscall.Sysinfo(&info); err != nil {
		if err == syscall.ENOSYS {
			fmt.Println("PASS sysinfo wrapper present; host returned ENOSYS")
			return
		}
		fail("sysinfo failed: %v", err)
	}
	if info.Uptime <= 0 {
		fail("bad uptime: %d", info.Uptime)
	}
	if info.Procs == 0 {
		fail("bad process count: %d", info.Procs)
	}
	if info.Totalram == 0 {
		fail("bad totalram: %d", info.Totalram)
	}
	fmt.Printf("PASS sysinfo uptime=%d procs=%d totalram=%d freeram=%d\n", info.Uptime, info.Procs, info.Totalram, info.Freeram)
}
