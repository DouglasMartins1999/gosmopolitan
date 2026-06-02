// Phase 5 probe: TCP KeepAlive period on Darwin.
// Verifies that SetKeepAlivePeriod sets TCP_KEEPALIVE (0x10) on Darwin.
// Regression test for TCP_KEEPIDLE → TCP_KEEPALIVE translation.
package main

import (
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
)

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
	raw.Control(func(fd uintptr) {
		// Darwin TCP_KEEPALIVE = 0x10
		keepidle, serr = syscall.GetsockoptInt(int(fd), syscall.IPPROTO_TCP, 0x10)
	})
	if serr != nil {
		fmt.Fprintf(os.Stderr, "FAIL: GetsockoptInt(TCP_KEEPALIVE=0x10): %v\n", serr)
		os.Exit(1)
	}
	if keepidle <= 0 {
		fmt.Fprintf(os.Stderr, "FAIL: TCP_KEEPALIVE = %d (expected > 0)\n", keepidle)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "OK   TCP_KEEPALIVE = %d\n", keepidle)
}
