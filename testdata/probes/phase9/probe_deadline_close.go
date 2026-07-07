package main

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"time"
)

func must(label string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", label, err)
		os.Exit(1)
	}
}

func main() {
	fmt.Println("=== Test 1: read deadline ===")
	testReadDeadline()
	fmt.Println("PASS read deadline")

	fmt.Println("\n=== Test 2: accept unblocks on close ===")
	testAcceptClose()
	fmt.Println("PASS accept close")

	fmt.Println("\nAll deadline/close probes PASSED")
}

func testReadDeadline() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	must("listen", err)
	defer ln.Close()
	fmt.Println("read deadline: listening", ln.Addr())

	accepted := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "accept: %v\n", err)
			os.Exit(1)
		}
		accepted <- c
	}()

	client, err := net.Dial("tcp", ln.Addr().String())
	must("dial", err)
	defer client.Close()
	server := <-accepted
	defer server.Close()
	fmt.Println("read deadline: connected")

	must("deadline", client.SetReadDeadline(time.Now().Add(100*time.Millisecond)))
	fmt.Println("read deadline: waiting for timeout")
	var buf [1]byte
	type readResult struct {
		n   int
		err error
	}
	done := make(chan readResult, 1)
	go func() {
		n, err := client.Read(buf[:])
		done <- readResult{n: n, err: err}
	}()
	var n int
	select {
	case r := <-done:
		n, err = r.n, r.err
	case <-time.After(5 * time.Second):
		stacks := make([]byte, 1<<20)
		sn := runtime.Stack(stacks, true)
		fmt.Fprintf(os.Stderr, "read deadline hung\n%s\n", stacks[:sn])
		os.Exit(1)
	}
	ne, ok := err.(net.Error)
	if !ok || !ne.Timeout() || n != 0 {
		fmt.Fprintf(os.Stderr, "deadline mismatch: n=%d err=%T %v\n", n, err, err)
		os.Exit(1)
	}
}

func testAcceptClose() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	must("listen2", err)
	fmt.Println("accept close: listening", ln.Addr())

	done := make(chan error, 1)
	go func() {
		_, err := ln.Accept()
		done <- err
	}()

	time.Sleep(50 * time.Millisecond)
	closed := make(chan error, 1)
	go func() {
		closed <- ln.Close()
	}()

	select {
	case err := <-closed:
		must("listener-close", err)
	case err := <-done:
		if err == nil {
			fmt.Fprintln(os.Stderr, "accept after close returned nil error")
			os.Exit(1)
		}
	case <-time.After(2 * time.Second):
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		fmt.Fprintf(os.Stderr, "listener close/accept timed out\n%s\n", buf[:n])
		fmt.Fprintln(os.Stderr, "listener close/accept timed out")
		os.Exit(1)
	}

	select {
	case err := <-done:
		if err == nil {
			fmt.Fprintln(os.Stderr, "accept after close returned nil error")
			os.Exit(1)
		}
	case err := <-closed:
		must("listener-close", err)
	case <-time.After(2 * time.Second):
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		fmt.Fprintf(os.Stderr, "listener close/accept second wait timed out\n%s\n", buf[:n])
		fmt.Fprintln(os.Stderr, "listener close/accept second wait timed out")
		os.Exit(1)
	}
}
