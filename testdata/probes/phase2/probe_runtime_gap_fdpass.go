// Phase 2 probe: documents that SCM_RIGHTS ancillary data on
// Unix sockets is not implemented in the Darwin-host side of the
// cosmo runtime. We do NOT implement it; this is a reproducer that
// fails the same way net/rpc and test/synctest expect.
//
// The probe creates a socketpair, tries to send a FD, and observes
// the failure mode.
package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		fmt.Println("SOCKETPAIR err:", err)
		os.Exit(1)
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])

	dummyFile, err := os.OpenFile("probe_runtime_gap_fdpass.tmp", os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		fmt.Println("DUMMY OPEN err:", err)
		os.Exit(1)
	}
	defer dummyFile.Close()
	defer os.Remove(dummyFile.Name())

	// Build a single-element oob with SCM_RIGHTS for dummyFile.Fd().
	oob := syscall.UnixRights(int(dummyFile.Fd()))

	// Try a zero-length sendmsg with the oob.
	n, err := syscall.SendmsgN(fds[0], nil, oob, nil, 0)
	fmt.Printf("SendmsgN n=%d err=%v\n", n, err)
	if err == syscall.ENOSYS || err == syscall.EOPNOTSUPP {
		fmt.Println("GAP: SendmsgN with SCM_RIGHTS oob is not implemented on Darwin-host (ENOSYS/EOPNOTSUPP).")
		os.Exit(0)
	}
	if err == syscall.EINVAL {
		fmt.Println("GAP: SendmsgN with SCM_RIGHTS oob returns EINVAL on Darwin-host. The host side does not parse ancillary data for SCM_RIGHTS; the FD never crosses the boundary.")
		os.Exit(0)
	}
	if err != nil {
		fmt.Println("UNEXPECTED err:", err)
		os.Exit(1)
	}
	fmt.Println("UNEXPECTED: SendmsgN with SCM_RIGHTS returned no error; n=", n)
	os.Exit(2)
}
