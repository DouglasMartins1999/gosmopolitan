// Phase 6 probe: signals interrupting time.Sleep
//
// Tests whether SIGURG (used by Go runtime for preemption) and
// SIGCHLD (from child processes) correctly interrupt nanosleep.
//
// This is critical for: goroutine preemption, context cancellation,
// graceful shutdown, and any code that depends on Sleep being interruptible.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	failures := 0

	// Test 1: SIGURG interrupting Sleep
	fmt.Println("=== Test 1: SIGURG interrupts time.Sleep ===")
	if err := testSIGURGSleep(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: SIGURG interrupts Sleep")
	}

	// Test 2: SIGCHLD from child process interrupting Sleep
	fmt.Println("\n=== Test 2: SIGCHLD interrupts time.Sleep ===")
	if err := testSIGCHLDSleep(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: SIGCHLD interrupts Sleep")
	}

	// Test 3: Signal during time.After
	fmt.Println("\n=== Test 3: Signal interrupts time.After ===")
	if err := testSignalAfter(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Signal interrupts time.After")
	}

	fmt.Printf("\n%d failures\n", failures)
	if failures > 0 {
		fmt.Println("\nGAP: Signals do not interrupt nanosleep on Darwin APE.")
		fmt.Println("IMPACT: Goroutine preemption, context cancellation, and graceful shutdown may hang.")
		fmt.Println("ROOT CAUSE: Cosmopolitan nanosleep implementation may not handle EINTR correctly on Darwin.")
		os.Exit(1)
	}
}

func testSIGURGSleep() error {
	// Set up signal handler
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGURG)

	// Start a goroutine that will send SIGURG to ourselves after 100ms
	go func() {
		time.Sleep(100 * time.Millisecond)
		syscall.Kill(syscall.Getpid(), syscall.SIGURG)
	}()

	start := time.Now()
	time.Sleep(2 * time.Second)
	elapsed := time.Since(start)

	// If sleep was interrupted, it should have returned early
	if elapsed > 1500*time.Millisecond {
		return fmt.Errorf("Sleep was not interrupted: elapsed=%v", elapsed)
	}
	return nil
}

func testSIGCHLDSleep() error {
	// Set up signal handler for SIGCHLD
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGCHLD)

	// Start a child process that exits after 100ms
	go func() {
		cmd := exec.Command("/bin/sh", "-c", "sleep 0.1")
		cmd.Run()
	}()

	start := time.Now()
	time.Sleep(2 * time.Second)
	elapsed := time.Since(start)

	// If sleep was interrupted by SIGCHLD, it should have returned early
	if elapsed > 1500*time.Millisecond {
		return fmt.Errorf("Sleep was not interrupted: elapsed=%v", elapsed)
	}
	return nil
}

func testSignalAfter() error {
	// Test that time.After is interrupted by signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGURG)

	go func() {
		time.Sleep(100 * time.Millisecond)
		syscall.Kill(syscall.Getpid(), syscall.SIGURG)
	}()

	start := time.Now()
	select {
	case <-time.After(2 * time.Second):
		elapsed := time.Since(start)
		if elapsed > 1500*time.Millisecond {
			return fmt.Errorf("time.After was not interrupted: elapsed=%v", elapsed)
		}
	}
	return nil
}
