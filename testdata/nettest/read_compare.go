package main

import (
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
	"unsafe"
)

func testReadMethod(method string, readFn func(fd int, conn net.Conn) (int, error)) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()

	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "[%s] Accept err=%v\n", method, err)
			return
		}
		defer conn.Close()

		tc := conn.(*net.TCPConn)
		raw, _ := tc.SyscallConn()
		var sfd int
		raw.Control(func(fd uintptr) { sfd = int(fd) })

		// Give client time to write
		time.Sleep(300 * time.Millisecond)

		n, err := readFn(sfd, conn)
		fmt.Fprintf(os.Stderr, "[%s] n=%d err=%v\n", method, n, err)
		conn.Write([]byte("ok"))
	}()

	time.Sleep(50 * time.Millisecond)
	conn, _ := net.Dial("tcp", addr)
	defer conn.Close()
	conn.Write([]byte("hello"))
	fmt.Fprintf(os.Stderr, "[%s] client wrote hello\n", method)

	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 100)
	n, err := conn.Read(buf)
	fmt.Fprintf(os.Stderr, "[%s] client read: n=%d err=%v\n", method, n, err)

	<-done
	ln.Close()
}

func main() {
	// Method 1: conn.Read (Go net.Conn)
	testReadMethod("conn.Read", func(fd int, conn net.Conn) (int, error) {
		buf := make([]byte, 100)
		return conn.Read(buf)
	})

	// Method 2: syscall.Read (cosmo wrapper)
	testReadMethod("syscall.Read", func(fd int, conn net.Conn) (int, error) {
		buf := make([]byte, 100)
		return syscall.Read(fd, buf)
	})

	// Method 3: RawSyscall6 with Linux SYS_READ=63 (arm64)
	testReadMethod("RawSyscall6/63", func(fd int, conn net.Conn) (int, error) {
		buf := make([]byte, 100)
		r1, _, errno := syscall.RawSyscall6(63, uintptr(fd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0, 0)
		if errno != 0 {
			return int(r1), fmt.Errorf("errno=%d", errno)
		}
		return int(r1), nil
	})

	// Method 4: RawSyscall6 with Darwin SYS_READ=3
	testReadMethod("RawSyscall6/3", func(fd int, conn net.Conn) (int, error) {
		buf := make([]byte, 100)
		r1, _, errno := syscall.RawSyscall6(3, uintptr(fd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0, 0)
		if errno != 0 {
			return int(r1), fmt.Errorf("errno=%d", errno)
		}
		return int(r1), nil
	})
}
