package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

func clockGettime(clockid uintptr) (syscall.Timespec, error) {
	var ts syscall.Timespec
	_, _, errno := syscall.Syscall(syscall.SYS_CLOCK_GETTIME, clockid, uintptr(unsafe.Pointer(&ts)), 0)
	if errno != 0 {
		return ts, errno
	}
	return ts, nil
}

func main() {
	if !syscall.CosmoHostWindows() {
		fmt.Println("PASS clocks use the native host implementation")
		return
	}
	realtime, err := clockGettime(0)
	if err != nil {
		panic(err)
	}
	now := time.Now().UnixNano()
	got := realtime.Sec*1_000_000_000 + realtime.Nsec
	delta := now - got
	if delta < 0 {
		delta = -delta
	}
	if delta > int64(5*time.Second) {
		panic(fmt.Sprintf("CLOCK_REALTIME differs from time.Now by %s", time.Duration(delta)))
	}

	first, err := clockGettime(1)
	if err != nil {
		panic(err)
	}
	time.Sleep(20 * time.Millisecond)
	second, err := clockGettime(1)
	if err != nil {
		panic(err)
	}
	if second.Sec < first.Sec || second.Sec == first.Sec && second.Nsec <= first.Nsec {
		panic(fmt.Sprintf("CLOCK_MONOTONIC did not advance: %#v -> %#v", first, second))
	}
	fmt.Println("PASS realtime and monotonic clocks")
}
