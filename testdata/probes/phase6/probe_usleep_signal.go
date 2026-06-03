// Phase 6 probe: signal interruption of usleep/nanosleep
//
// Tests whether raw nanosleep is interrupted by signals on Darwin APE.
// This affects short delays in the runtime (usleep).
package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var _ = unsafe.Pointer(nil)

func main() {
	// Test 1: Check if usleep returns early when SIGURG is received
	fmt.Println("=== Test 1: usleep interrupted by SIGURG ===")
	if err := testUsleepInterrupted(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		fmt.Println("NOTE: usleep may use wrong syscall when __hostos=0")
		os.Exit(1)
	}
	fmt.Println("PASS: usleep interrupted by signal")
}

func testUsleepInterrupted() error {
	// Set up a timer to send SIGURG after 100ms
	go func() {
		time.Sleep(100 * time.Millisecond)
		syscall.Kill(syscall.Getpid(), syscall.SIGURG)
	}()

	// Call usleep for 2 seconds (2000000 microseconds)
	// If interrupted, it should return early.
	start := time.Now()
	usleep(2000000) // 2 seconds
	elapsed := time.Since(start)

	if elapsed > 1500*time.Millisecond {
		return fmt.Errorf("usleep not interrupted: elapsed=%v", elapsed)
	}
	fmt.Printf("usleep returned early after %v\n", elapsed)
	return nil
}

//go:linkname usleep runtime.usleep
func usleep(usec uint32)
