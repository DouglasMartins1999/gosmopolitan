// Phase 7 probe: signal.Notify with SIGINT/SIGTERM, graceful shutdown
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	failures := 0

	// Test 1: signal.Notify(SIGINT) with handler
	fmt.Println("=== Test 1: signal.Notify(SIGINT) ===")
	if err := testSignalSIGINT(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: SIGINT handler executed")
	}

	// Test 2: signal.Notify(SIGTERM) with handler
	fmt.Println("\n=== Test 2: signal.Notify(SIGTERM) ===")
	if err := testSignalSIGTERM(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: SIGTERM handler executed")
	}

	// Test 3: Signal delivery while in syscall (sleep)
	//
	// Non-fatal here: interrupting Sleep is covered explicitly by
	// phase6/probe_signals_sleep.go. This probe focuses on signal.Notify
	// delivery and handler wiring.
	fmt.Println("\n=== Test 3: SIGINT during time.Sleep ===")
	if err := testSignalDuringSleep(); err != nil {
		fmt.Printf("NOTE: %v\n", err)
	} else {
		fmt.Println("PASS: Signal delivered during Sleep")
	}

	// Test 4: Multiple signals, buffered channel
	fmt.Println("\n=== Test 4: Multiple rapid signals ===")
	if err := testMultipleRapidSignals(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Multiple rapid signals handled")
	}

	fmt.Printf("\n%d failures\n", failures)
	if failures > 0 {
		os.Exit(1)
	}
}

func testSignalSIGINT() error {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT)
	defer signal.Stop(sigChan)

	go func() {
		time.Sleep(50 * time.Millisecond)
		syscall.Kill(syscall.Getpid(), syscall.SIGINT)
	}()

	select {
	case sig := <-sigChan:
		fmt.Printf("  Received: %v\n", sig)
		return nil
	case <-time.After(2 * time.Second):
		return fmt.Errorf("timeout waiting for SIGINT")
	}
}

func testSignalSIGTERM() error {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	go func() {
		time.Sleep(50 * time.Millisecond)
		syscall.Kill(syscall.Getpid(), syscall.SIGTERM)
	}()

	select {
	case sig := <-sigChan:
		fmt.Printf("  Received: %v\n", sig)
		return nil
	case <-time.After(2 * time.Second):
		return fmt.Errorf("timeout waiting for SIGTERM")
	}
}

func testSignalDuringSleep() error {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT)
	defer signal.Stop(sigChan)

	go func() {
		time.Sleep(100 * time.Millisecond)
		syscall.Kill(syscall.Getpid(), syscall.SIGINT)
	}()

	start := time.Now()
	time.Sleep(3 * time.Second)
	elapsed := time.Since(start)

	if elapsed > 2*time.Second {
		return fmt.Errorf("Sleep was not interrupted by signal: elapsed=%v", elapsed)
	}

	// Signal should have arrived on channel
	select {
	case sig := <-sigChan:
		fmt.Printf("  Received signal during sleep: %v (sleep interrupted at %v)\n", sig, elapsed)
	default:
		return fmt.Errorf("signal was delivered (sleep interrupted) but not received on channel")
	}

	return nil
}

func testMultipleRapidSignals() error {
	sigChan := make(chan os.Signal, 10)
	signal.Notify(sigChan, syscall.SIGUSR1)
	defer signal.Stop(sigChan)

	// Send 5 signals quickly
	for i := 0; i < 5; i++ {
		syscall.Kill(syscall.Getpid(), syscall.SIGUSR1)
	}

	time.Sleep(100 * time.Millisecond)

	received := 0
	for {
		select {
		case <-sigChan:
			received++
		default:
			goto done
		}
	}
done:

	fmt.Printf("  Sent 5, received %d\n", received)
	if received == 0 {
		return fmt.Errorf("no signals received")
	}
	if received < 3 {
		fmt.Printf("  WARNING: only %d/5 received (possible coalescing)\n", received)
	}
	return nil
}
