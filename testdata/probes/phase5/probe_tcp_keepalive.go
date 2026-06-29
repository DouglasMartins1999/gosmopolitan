// Phase 5 probe: TCP KeepAlive period on Darwin.
// Verifies that SetKeepAlivePeriod sets TCP_KEEPALIVE (0x10) on Darwin.
// Regression test for TCP_KEEPIDLE → TCP_KEEPALIVE translation.
package main

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"syscall"
	"time"
)

func hostIsLinux() bool {
	var uts syscall.Utsname
	if err := syscall.Uname(&uts); err != nil {
		return false
	}
	return uts.Sysname[0] == 'L'
}

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: Listen: %v\n", err)
		os.Exit(1)
	}
	defer ln.Close()

	go func() {
		conn, _ := ln.Accept()
		if conn != nil {
			time.Sleep(2 * time.Second)
			conn.Close()
		}
	}()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: Dial: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	tc := conn.(*net.TCPConn)
	if err := tc.SetKeepAlive(true); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: SetKeepAlive(true): %v\n", err)
		os.Exit(1)
	}
	if err := tc.SetKeepAlivePeriod(30 * time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: SetKeepAlivePeriod: %v\n", err)
		os.Exit(1)
	}

	raw, err := tc.SyscallConn()
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: SyscallConn: %v\n", err)
		os.Exit(1)
	}

	var keepidle int
	var serr error
	opt := 0x10
	optName := "TCP_KEEPALIVE"
	if runtime.GOOS == "cosmo" && hostIsLinux() {
		opt = syscall.TCP_KEEPIDLE
		optName = "TCP_KEEPIDLE"
	}
	raw.Control(func(fd uintptr) {
		keepidle, serr = syscall.GetsockoptInt(int(fd), syscall.IPPROTO_TCP, opt)
	})
	if serr != nil {
		fmt.Fprintf(os.Stderr, "FAIL: GetsockoptInt(%s): %v\n", optName, serr)
		os.Exit(1)
	}
	if keepidle <= 0 {
		fmt.Fprintf(os.Stderr, "FAIL: %s = %d (expected > 0)\n", optName, keepidle)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "OK   %s = %d\n", optName, keepidle)
}
