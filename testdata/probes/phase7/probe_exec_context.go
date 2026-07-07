// Phase 7 probe: exec.CommandContext, Cancel, WaitDelay
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func main() {
	if runHelperMode() {
		return
	}

	failures := 0

	// Test 1: exec.CommandContext with timeout
	fmt.Println("=== Test 1: exec.CommandContext timeout ===")
	if err := testCommandContextTimeout(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: CommandContext timeout kills process")
	}

	// Test 2: Cmd.Cancel
	fmt.Println("\n=== Test 2: Cmd.Cancel ===")
	if err := testCmdCancel(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Cancel kills process")
	}

	// Test 3: WaitDelay after Cancel
	fmt.Println("\n=== Test 3: WaitDelay after Cancel ===")
	if err := testWaitDelay(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: WaitDelay works")
	}

	// Test 4: StdoutPipe with partial read then Cancel
	fmt.Println("\n=== Test 4: StdoutPipe partial read + Cancel ===")
	if err := testStdoutPipeCancel(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: StdoutPipe partial read + Cancel")
	}

	fmt.Printf("\n%d failures\n", failures)
	if failures > 0 {
		os.Exit(1)
	}
}

func runHelperMode() bool {
	if len(os.Args) < 2 || os.Args[1] != "helper" {
		return false
	}
	if len(os.Args) < 3 {
		os.Exit(2)
	}
	switch os.Args[2] {
	case "sleep":
		for {
			time.Sleep(time.Hour)
		}
	case "lines":
		for i := 1; i <= 3; i++ {
			fmt.Printf("line %d\n", i)
			time.Sleep(time.Second)
		}
	default:
		os.Exit(2)
	}
	os.Exit(0)
	return true
}

func helperCmd(ctx context.Context, mode string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, os.Args[0], "helper", mode)
	return cmd
}

func testCommandContextTimeout() error {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	cmd := helperCmd(ctx, "sleep")
	start := time.Now()
	err := cmd.Run()
	elapsed := time.Since(start)

	if err == nil {
		return fmt.Errorf("expected error (timeout), got nil")
	}
	if elapsed > 2*time.Second {
		return fmt.Errorf("process took too long to die: %v", elapsed)
	}
	if !cmd.ProcessState.Exited() {
		ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
		if !ok || !ws.Signaled() {
			return fmt.Errorf("process state not exited/signaled after context timeout")
		}
	}
	return nil
}

func testCmdCancel() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := helperCmd(ctx, "sleep")
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start: %w", err)
	}

	time.Sleep(50 * time.Millisecond)

	start := time.Now()
	if err := cmd.Cancel(); err != nil {
		return fmt.Errorf("Cancel: %w", err)
	}

	err := cmd.Wait()
	elapsed := time.Since(start)

	if elapsed > 2*time.Second {
		return fmt.Errorf("Cancel took too long: %v", elapsed)
	}
	_ = err // Cancel always results in an error from Wait
	return nil
}

func testWaitDelay() error {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	cmd := helperCmd(ctx, "sleep")
	cmd.Cancel = func() error {
		// Don't kill the process — let WaitDelay handle it
		return nil
	}
	cmd.WaitDelay = 200 * time.Millisecond

	start := time.Now()
	err := cmd.Run()
	elapsed := time.Since(start)

	if err == nil {
		return fmt.Errorf("expected error (WaitDelay), got nil")
	}
	if elapsed > 2*time.Second {
		return fmt.Errorf("WaitDelay took too long: %v", elapsed)
	}
	return nil
}

func testStdoutPipeCancel() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := helperCmd(ctx, "lines")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("StdoutPipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start: %w", err)
	}

	buf := make([]byte, 10)
	n, err := stdout.Read(buf)
	if err != nil {
		return fmt.Errorf("first read: %w", err)
	}
	fmt.Printf("  Read %d bytes: %s", n, string(buf[:n]))

	// Cancel while process is still running
	if err := cmd.Cancel(); err != nil {
		return fmt.Errorf("Cancel: %w", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case err := <-done:
		fmt.Printf("  Wait returned: %v\n", err)
	case <-time.After(3 * time.Second):
		return fmt.Errorf("Wait hung after Cancel")
	}

	return nil
}
