package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
)

func main() {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		fmt.Println("FAIL listen:", err)
		os.Exit(1)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		fmt.Println("FAIL close:", err)
		os.Exit(1)
	}

	start := time.Now()
	conn, err := net.DialTimeout("tcp4", addr, 5*time.Second)
	elapsed := time.Since(start)
	if conn != nil {
		conn.Close()
		fmt.Println("FAIL connected to closed listener")
		os.Exit(1)
	}
	if err == nil {
		fmt.Println("FAIL dial returned no error")
		os.Exit(1)
	}
	if elapsed >= 2500*time.Millisecond {
		fmt.Printf("FAIL refusal took %s: %v\n", elapsed, err)
		os.Exit(1)
	}
	if syscall.CosmoHostWindows() && !errors.Is(err, syscall.ECONNREFUSED) {
		fmt.Printf("FAIL error is not ECONNREFUSED: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("PASS refused in %s: %v\n", elapsed, err)
}
