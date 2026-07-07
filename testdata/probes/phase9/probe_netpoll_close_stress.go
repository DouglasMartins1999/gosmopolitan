package main

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"time"
)

func main() {
	for i := 0; i < 100; i++ {
		if i%10 == 0 {
			fmt.Printf("accept-close iteration %d\n", i)
		}
		testAcceptClose(i)
	}
	for i := 0; i < 100; i++ {
		if i%10 == 0 {
			fmt.Printf("conn-close iteration %d\n", i)
		}
		testConnClose(i)
	}
	fmt.Println("All netpoll close stress probes PASSED")
}

func testAcceptClose(iter int) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		die("listen", iter, err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := ln.Accept()
		done <- err
	}()
	time.Sleep(time.Millisecond)
	closeDone := make(chan error, 1)
	go func() {
		closeDone <- ln.Close()
	}()
	select {
	case err := <-closeDone:
		if err != nil {
			die("listener close", iter, err)
		}
	case <-time.After(2 * time.Second):
		dieWithStacks("listener close", iter, fmt.Errorf("timeout"))
	}
	select {
	case err := <-done:
		if err == nil {
			die("accept close", iter, fmt.Errorf("nil error"))
		}
	case <-time.After(2 * time.Second):
		dieWithStacks("accept close", iter, fmt.Errorf("timeout"))
	}
}

func testConnClose(iter int) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		die("listen conn", iter, err)
	}
	defer ln.Close()

	accepted := make(chan net.Conn, 1)
	acceptErr := make(chan error, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			acceptErr <- err
			return
		}
		accepted <- c
	}()

	client, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
	if err != nil {
		die("dial", iter, err)
	}
	var server net.Conn
	select {
	case server = <-accepted:
	case err := <-acceptErr:
		die("accept conn", iter, err)
	case <-time.After(2 * time.Second):
		dieWithStacks("accept conn", iter, fmt.Errorf("timeout"))
	}

	readDone := make(chan error, 1)
	go func() {
		var buf [1]byte
		_, err := server.Read(buf[:])
		readDone <- err
	}()
	if err := client.Close(); err != nil {
		die("client close", iter, err)
	}
	select {
	case err := <-readDone:
		if err == nil {
			die("server read close", iter, fmt.Errorf("nil error"))
		}
	case <-time.After(2 * time.Second):
		dieWithStacks("server read close", iter, fmt.Errorf("timeout"))
	}
	if err := server.Close(); err != nil {
		die("server close", iter, err)
	}
}

func die(label string, iter int, err error) {
	fmt.Fprintf(os.Stderr, "%s[%d]: %v\n", label, iter, err)
	os.Exit(1)
}

func dieWithStacks(label string, iter int, err error) {
	buf := make([]byte, 1<<20)
	n := runtime.Stack(buf, true)
	fmt.Fprintf(os.Stderr, "%s[%d]: %v\n%s\n", label, iter, err, buf[:n])
	os.Exit(1)
}
