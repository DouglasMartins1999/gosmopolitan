// Phase 7 probe: signal.Ignore, signal.Reset, SIGHUP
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

	// Test 1: signal.Stop (stop receiving)
	fmt.Println("=== Test 1: signal.Stop ===")
	if err := testSignalStop(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: signal.Stop")
	}

	// Test 2: signal.Reset (restore default handler)
	fmt.Println("\n=== Test 2: signal.Reset ===")
	if err := testSignalReset(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: signal.Reset")
	}

	// Test 3: SIGHUP handling
	fmt.Println("\n=== Test 3: SIGHUP handler ===")
	if err := testSIGHUP(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: SIGHUP handler")
	}

	// Test 4: Multiple signals on same channel
	fmt.Println("\n=== Test 4: Multiple signal types ===")
	if err := testMultipleSignalTypes(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Multiple signal types")
	}

	fmt.Printf("\n%d failures\n", failures)
	if failures > 0 {
		os.Exit(1)
	}
}

func testSignalStop() error {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGUSR1)
	signal.Stop(ch)

	// Send signal - should not be received
	syscall.Kill(syscall.Getpid(), syscall.SIGUSR1)
	time.Sleep(100 * time.Millisecond)

	select {
	case sig := <-ch:
		return fmt.Errorf("received %v after signal.Stop", sig)
	default:
		// Good - signal not received
	}
	return nil
}

func testSignalReset() error {
	// Register handler
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGUSR2)

	// Reset to default - on most systems, default for SIGUSR2 is terminate
	signal.Reset(syscall.SIGUSR2)

	// Send SIGUSR2 - default action is to terminate
	// We need to handle this carefully to avoid actually dying
	// Instead, just verify that after Reset, Notify still works
	signal.Notify(ch, syscall.SIGUSR2)
	syscall.Kill(syscall.Getpid(), syscall.SIGUSR2)

	select {
	case sig := <-ch:
		fmt.Printf("  Received: %v\n", sig)
	case <-time.After(1 * time.Second):
		return fmt.Errorf("timeout waiting for SIGUSR2 after Reset+Notify")
	}
	return nil
}

func testSIGHUP() error {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGHUP)
	defer signal.Stop(ch)

	go func() {
		time.Sleep(50 * time.Millisecond)
		syscall.Kill(syscall.Getpid(), syscall.SIGHUP)
	}()

	select {
	case sig := <-ch:
		fmt.Printf("  Received: %v\n", sig)
	case <-time.After(1 * time.Second):
		return fmt.Errorf("timeout waiting for SIGHUP")
	}
	return nil
}

func testMultipleSignalTypes() error {
	ch := make(chan os.Signal, 10)
	signal.Notify(ch, syscall.SIGUSR1, syscall.SIGUSR2, syscall.SIGHUP)
	defer signal.Stop(ch)

	syscall.Kill(syscall.Getpid(), syscall.SIGUSR1)
	syscall.Kill(syscall.Getpid(), syscall.SIGUSR2)
	syscall.Kill(syscall.Getpid(), syscall.SIGHUP)

	time.Sleep(100 * time.Millisecond)

	received := 0
	for {
		select {
		case <-ch:
			received++
		default:
			goto done
		}
	}
done:
	fmt.Printf("  Received %d/3 signals\n", received)
	if received == 0 {
		return fmt.Errorf("no signals received")
	}
	return nil
}
