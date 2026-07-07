// Phase 8 probe: os/exec matrix (pipes, context, Dir, Env, ExtraFiles)
//
// Runs under both GOOS=darwin and GOOS=cosmo to compare behavior.
package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"syscall"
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
	case "out-err":
		fmt.Fprintln(os.Stdout, "out")
		fmt.Fprintln(os.Stderr, "err")
	case "env-pwd":
		fmt.Println(os.Getenv("MY_VAR"))
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(wd)
	case "cat-fd3":
		f := os.NewFile(3, "extra")
		if f == nil {
			fmt.Fprintln(os.Stderr, "missing fd 3")
			os.Exit(1)
		}
		defer f.Close()
		if _, err := io.Copy(os.Stdout, f); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "slow-lines":
		for i := 1; i <= 5; i++ {
			fmt.Printf("line %d\n", i)
			time.Sleep(time.Second)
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

func hostWindows() bool {
	return runtime.GOOS == "cosmo" && syscall.CosmoHostWindows()
}

func testBasicExec() {
	out, err := helperCmd("echo", "hello").CombinedOutput()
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
	cmd := helperCmdContext(ctx, "sleep")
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
	_ = elapsed
	_ = err
	fmt.Println("PASS CommandContextTimeout")
}

func testStdoutStderrPipes() {
	cmd := helperCmd("out-err")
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
	outDone := make(chan error, 1)
	errDone := make(chan error, 1)
	go func() {
		_, err := outBuf.ReadFrom(stdout)
		outDone <- err
	}()
	go func() {
		_, err := errBuf.ReadFrom(stderr)
		errDone <- err
	}()
	if err := <-outDone; err != nil {
		check("StdoutStderrPipes/stdout-read", err)
		return
	}
	if err := <-errDone; err != nil {
		check("StdoutStderrPipes/stderr-read", err)
		return
	}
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
	cmd := helperCmd("env-pwd")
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
	if hostWindows() {
		fmt.Println("SKIP ExtraFiles on Windows host")
		return
	}
	f, err := os.CreateTemp("", "probe_extra_")
	if err != nil {
		check("ExtraFiles/create", err)
		return
	}
	defer os.Remove(f.Name())
	f.Write([]byte("extra_data"))
	f.Seek(0, 0)

	cmd := helperCmd("cat-fd3")
	cmd.ExtraFiles = []*os.File{f}
	out, err := cmd.CombinedOutput()
	if err != nil {
		check("ExtraFiles/exec", fmt.Errorf("%w output=%q", err, string(out)))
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
	cmd := helperCmdContext(ctx, "slow-lines")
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
	_ = elapsed
	_ = buf.Len()
	fmt.Println("PASS CancelWithPipes")
}

func testWaitDelay() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	cmd := helperCmdContext(ctx, "sleep")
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
	_ = elapsed
	fmt.Println("PASS WaitDelay")
}
