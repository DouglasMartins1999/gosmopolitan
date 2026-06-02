package main

import (
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
)

func main() {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()

	go func() {
		conn, _ := ln.Accept()
		defer conn.Close()

		tc := conn.(*net.TCPConn)
		raw, _ := tc.SyscallConn()
		var sfd int
		raw.Control(func(fd uintptr) { sfd = int(fd) })
		fmt.Fprintf(os.Stderr, "[srv] accepted fd=%d\n", sfd)

		// Wait for client to write
		time.Sleep(200 * time.Millisecond)

		// Try raw syscall.Read on the fd (bypassing poller)
		buf := make([]byte, 100)
		n, err := syscall.Read(sfd, buf)
		fmt.Fprintf(os.Stderr, "[srv] syscall.Read: n=%d err=%v data=%q\n", n, err, string(buf[:n]))

		// Write response
		conn.Write([]byte("ok"))
	}()

	time.Sleep(50 * time.Millisecond)
	conn, _ := net.Dial("tcp", addr)
	defer conn.Close()
	conn.Write([]byte("hello"))
	fmt.Fprintf(os.Stderr, "[cli] wrote hello\n")

	time.Sleep(500 * time.Millisecond)
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 100)
	n, err := conn.Read(buf)
	fmt.Fprintf(os.Stderr, "[cli] Read: n=%d err=%v\n", n, err)
}
