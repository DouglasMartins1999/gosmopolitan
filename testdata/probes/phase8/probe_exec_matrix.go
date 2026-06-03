// Phase 8 probe: os/exec matrix (pipes, context, Dir, Env, ExtraFiles)
//
// Runs under both GOOS=darwin and GOOS=cosmo to compare behavior.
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
	fmt.Printf("GOOS=%s GOARCH=%s\n", os.Getenv("GOOS"), os.Getenv("GOARCH"))

	testBasicExec()
	testCommandContextTimeout()
	testStdoutStderrPipes()
	testDirAndEnv()
	testExtraFiles()
	testCancelWithPipes()
	testWaitDelay()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll exec matrix probes PASSED")
}

func testBasicExec() {
	out, err := exec.Command("/bin/echo", "hello").CombinedOutput()
	if err != nil {
		check("BasicExec", err)
		return
	}
	if string(bytes.TrimSpace(out)) != "hello" {
		check("BasicExec", fmt.Errorf("got %q", string(out)))
		return
	}
	fmt.Println("PASS BasicExec")
}

func testCommandContextTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", "sleep 30")
	start := time.Now()
	err := cmd.Run()
	elapsed := time.Since(start)
	if err == nil {
		check("CommandContextTimeout", fmt.Errorf("expected error, got nil"))
		return
	}
	if elapsed > 2*time.Second {
		check("CommandContextTimeout", fmt.Errorf("took too long: %v", elapsed))
		return
	}
	fmt.Printf("PASS CommandContextTimeout: %v (err=%v)\n", elapsed, err)
}

func testStdoutStderrPipes() {
	cmd := exec.Command("/bin/sh", "-c", "echo out; echo err >&2")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		check("StdoutStderrPipes/stdout", err)
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		check("StdoutStderrPipes/stderr", err)
		return
	}
	if err := cmd.Start(); err != nil {
		check("StdoutStderrPipes/start", err)
		return
	}
	var outBuf, errBuf bytes.Buffer
	go outBuf.ReadFrom(stdout)
	go errBuf.ReadFrom(stderr)
	err = cmd.Wait()
	if err != nil {
		check("StdoutStderrPipes/wait", err)
		return
	}
	if string(bytes.TrimSpace(outBuf.Bytes())) != "out" {
		check("StdoutStderrPipes/stdout-content", fmt.Errorf("got %q", outBuf.String()))
		return
	}
	if string(bytes.TrimSpace(errBuf.Bytes())) != "err" {
		check("StdoutStderrPipes/stderr-content", fmt.Errorf("got %q", errBuf.String()))
		return
	}
	fmt.Println("PASS StdoutStderrPipes")
}

func testDirAndEnv() {
	cmd := exec.Command("/bin/sh", "-c", "echo $MY_VAR; pwd")
	cmd.Env = append(os.Environ(), "MY_VAR=test_value_42")
	cmd.Dir = "/tmp"
	out, err := cmd.CombinedOutput()
	if err != nil {
		check("DirAndEnv", err)
		return
	}
	s := string(out)
	if !bytes.Contains(out, []byte("test_value_42")) {
		check("DirAndEnv/var", fmt.Errorf("MY_VAR not in output: %s", s))
		return
	}
	if !bytes.Contains(out, []byte("/tmp")) {
		check("DirAndEnv/dir", fmt.Errorf("pwd not /tmp: %s", s))
		return
	}
	fmt.Println("PASS DirAndEnv")
}

func testExtraFiles() {
	f, err := os.CreateTemp("", "probe_extra_")
	if err != nil {
		check("ExtraFiles/create", err)
		return
	}
	defer os.Remove(f.Name())
	f.Write([]byte("extra_data"))
	f.Seek(0, 0)

	cmd := exec.Command("/bin/sh", "-c", "cat <&3")
	cmd.ExtraFiles = []*os.File{f}
	out, err := cmd.CombinedOutput()
	if err != nil {
		check("ExtraFiles/exec", err)
		f.Close()
		return
	}
	f.Close()
	if string(bytes.TrimSpace(out)) != "extra_data" {
		check("ExtraFiles/content", fmt.Errorf("got %q", string(out)))
		return
	}
	fmt.Println("PASS ExtraFiles")
}

func testCancelWithPipes() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", "for i in 1 2 3 4 5; do echo line $i; sleep 1; done")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		check("CancelWithPipes/pipe", err)
		return
	}
	if err := cmd.Start(); err != nil {
		check("CancelWithPipes/start", err)
		return
	}
	var buf bytes.Buffer
	go buf.ReadFrom(stdout)
	start := time.Now()
	err = cmd.Wait()
	elapsed := time.Since(start)
	if err == nil {
		check("CancelWithPipes", fmt.Errorf("expected error"))
		return
	}
	if elapsed > 2*time.Second {
		check("CancelWithPipes/slow", fmt.Errorf("took %v", elapsed))
		return
	}
	fmt.Printf("PASS CancelWithPipes: %v (read %d bytes)\n", elapsed, buf.Len())
}

func testWaitDelay() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", "sleep 30")
	cmd.Cancel = func() error {
		return nil // don't kill, let WaitDelay handle it
	}
	cmd.WaitDelay = 300 * time.Millisecond
	start := time.Now()
	err := cmd.Run()
	elapsed := time.Since(start)
	if err == nil {
		check("WaitDelay", fmt.Errorf("expected error"))
		return
	}
	if elapsed > 2*time.Second {
		check("WaitDelay/slow", fmt.Errorf("took %v", elapsed))
		return
	}
	_ = err
	fmt.Printf("PASS WaitDelay: %v\n", elapsed)
}
