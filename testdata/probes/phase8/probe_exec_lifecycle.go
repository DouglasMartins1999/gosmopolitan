// Phase 8 probe: os/exec process and handle lifecycle
//
// This intentionally overlaps a small part of probe_exec_matrix, but keeps the
// failure mode focused. Windows-host regressions in CreateProcessW/stdio pipes/
// process-handle cleanup have previously crashed immediately after the first
// successful CombinedOutput, before the larger exec matrix could report a
// useful failing subtest.
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

var failures []string

func check(name string, err error) {
	if err != nil {
		failures = append(failures, fmt.Sprintf("%s: %v", name, err))
		fmt.Printf("FAIL %s: %v\n", name, err)
	}
}

func main() {
	if runHelperMode() {
		return
	}

	testCombinedOutputLifecycle()
	testSequentialCombinedOutput()
	testContextAfterPipeLifecycle()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll exec lifecycle probes PASSED")
}

func runHelperMode() bool {
	if len(os.Args) < 2 || os.Args[1] != "helper" {
		return false
	}
	if len(os.Args) < 3 {
		os.Exit(2)
	}
	switch os.Args[2] {
	case "echo":
		if len(os.Args) > 3 {
			fmt.Println(os.Args[3])
		}
	case "sleep":
		for {
			time.Sleep(time.Hour)
		}
	default:
		os.Exit(2)
	}
	os.Exit(0)
	return true
}

func helperCmd(args ...string) *exec.Cmd {
	all := append([]string{"helper"}, args...)
	return exec.Command(os.Args[0], all...)
}

func helperCmdContext(ctx context.Context, args ...string) *exec.Cmd {
	all := append([]string{"helper"}, args...)
	return exec.CommandContext(ctx, os.Args[0], all...)
}

func testCombinedOutputLifecycle() {
	out, err := helperCmd("echo", "lifecycle").CombinedOutput()
	if err != nil {
		check("CombinedOutputLifecycle", err)
		return
	}
	if string(bytes.TrimSpace(out)) != "lifecycle" {
		check("CombinedOutputLifecycle/output", fmt.Errorf("got %q", string(out)))
		return
	}
	fmt.Println("PASS CombinedOutputLifecycle")
}

func testSequentialCombinedOutput() {
	for i := 0; i < 3; i++ {
		out, err := helperCmd("echo", "again").CombinedOutput()
		if err != nil {
			check("SequentialCombinedOutput", fmt.Errorf("iteration %d: %w", i, err))
			return
		}
		if string(bytes.TrimSpace(out)) != "again" {
			check("SequentialCombinedOutput/output", fmt.Errorf("iteration %d got %q", i, string(out)))
			return
		}
	}
	fmt.Println("PASS SequentialCombinedOutput")
}

func testContextAfterPipeLifecycle() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := helperCmdContext(ctx, "sleep").Run()
	elapsed := time.Since(start)
	if err == nil {
		check("ContextAfterPipeLifecycle", fmt.Errorf("expected timeout error, got nil"))
		return
	}
	if elapsed > 2*time.Second {
		check("ContextAfterPipeLifecycle/slow", fmt.Errorf("took %v", elapsed))
		return
	}
	fmt.Println("PASS ContextAfterPipeLifecycle")
}
