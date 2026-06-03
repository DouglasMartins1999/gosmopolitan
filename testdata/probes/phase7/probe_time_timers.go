// Phase 7 probe: time.Timer, Ticker, Timer.Stop
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	failures := 0

	// Test 1: Timer.Stop before fire
	fmt.Println("=== Test 1: Timer.Stop before fire ===")
	if err := testTimerStop(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Timer.Stop before fire")
	}

	// Test 2: Timer.Reset
	fmt.Println("\n=== Test 2: Timer.Reset ===")
	if err := testTimerReset(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Timer.Reset")
	}

	// Test 3: Ticker fires multiple times
	fmt.Println("\n=== Test 3: Ticker fires ===")
	if err := testTicker(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Ticker fires")
	}

	// Test 4: Ticker.Stop
	fmt.Println("\n=== Test 4: Ticker.Stop ===")
	if err := testTickerStop(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Ticker.Stop")
	}

	// Test 5: Timer with 0 duration
	fmt.Println("\n=== Test 5: Timer zero duration ===")
	if err := testTimerZero(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Timer zero duration")
	}

	fmt.Printf("\n%d failures\n", failures)
	if failures > 0 {
		os.Exit(1)
	}
}

func testTimerStop() error {
	t := time.NewTimer(500 * time.Millisecond)
	if !t.Stop() {
		return fmt.Errorf("Stop returned false before timer fired")
	}
	select {
	case <-t.C:
		return fmt.Errorf("timer fired after Stop")
	case <-time.After(200 * time.Millisecond):
		// Good - timer didn't fire
	}
	return nil
}

func testTimerReset() error {
	t := time.NewTimer(1 * time.Second)
	if !t.Stop() {
		return fmt.Errorf("Stop returned false")
	}
	t.Reset(100 * time.Millisecond)

	select {
	case <-t.C:
		// Good - timer fired after reset
	case <-time.After(500 * time.Millisecond):
		return fmt.Errorf("timer didn't fire after Reset")
	}
	return nil
}

func testTicker() error {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	count := 0
	timeout := time.After(300 * time.Millisecond)
	for count < 3 {
		select {
		case <-ticker.C:
			count++
		case <-timeout:
			return fmt.Errorf("only received %d ticks in 300ms (expected >=3)", count)
		}
	}
	fmt.Printf("  Received %d ticks\n", count)
	return nil
}

func testTickerStop() error {
	ticker := time.NewTicker(50 * time.Millisecond)
	ticker.Stop()

	select {
	case <-ticker.C:
		return fmt.Errorf("ticker fired after Stop")
	case <-time.After(200 * time.Millisecond):
		// Good - ticker stopped
	}
	return nil
}

func testTimerZero() error {
	t := time.NewTimer(0)
	defer t.Stop()

	select {
	case <-t.C:
		// Good - zero timer fires immediately
	case <-time.After(100 * time.Millisecond):
		return fmt.Errorf("zero timer didn't fire immediately")
	}
	return nil
}
