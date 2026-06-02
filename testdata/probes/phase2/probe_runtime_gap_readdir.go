// Phase 2 probe: documents that ReadDirent/Getdents is not implemented
// in the Darwin-host side of the cosmo runtime. Pure reproducer + reporter;
// no implementation attempted here.
package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	d, err := os.Open(".")
	if err != nil {
		fmt.Println("OPEN err:", err)
		os.Exit(1)
	}
	defer d.Close()

	buf := make([]byte, 4096)
	n, err := syscall.ReadDirent(int(d.Fd()), buf)
	fmt.Printf("ReadDirent n=%d err=%v\n", n, err)
	if err == syscall.ENOSYS {
		fmt.Println("GAP: ReadDirent returns ENOSYS on Darwin-host. Darwin uses getdirentries64; cosmo only declares getdents (Linux) in zsyscall_cosmo*.go.")
		os.Exit(0)
	}
	if err != nil {
		fmt.Println("UNEXPECTED err:", err)
		os.Exit(1)
	}
	fmt.Println("UNEXPECTED: ReadDirent returned n=", n, "without error")
	os.Exit(2)
}
