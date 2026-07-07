package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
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
	if mode := os.Getenv("PROBE_CHILD_MODE"); mode != "" {
		runChild(mode)
		return
	}
	testSelfExecStdout()
	testSelfExecEnv()
	testSelfExecDir()
	testSelfExecContext()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll portable exec probes PASSED")
}

func runChild(mode string) {
	switch mode {
	case "stdout":
		fmt.Print("hello-child")
	case "env":
		fmt.Print(os.Getenv("PROBE_VALUE"))
	case "pwd":
		wd, _ := os.Getwd()
		fmt.Print(wd)
	case "sleep":
		for {
			time.Sleep(time.Hour)
		}
	}
	os.Exit(0)
}

func selfCmd(mode string) *exec.Cmd {
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), "PROBE_CHILD_MODE="+mode)
	return cmd
}

func testSelfExecStdout() {
	cmd := selfCmd("stdout")
	out, err := cmd.Output()
	check("selfExec.Stdout", err)
	if string(bytes.TrimSpace(out)) != "hello-child" {
		check("selfExec.StdoutOutput", fmt.Errorf("got %q", out))
		return
	}
	fmt.Println("PASS SelfExecStdout")
}

func testSelfExecEnv() {
	cmd := selfCmd("env")
	cmd.Env = append(cmd.Env, "PROBE_VALUE=xyz")
	out, err := cmd.Output()
	check("selfExec.Env", err)
	if string(bytes.TrimSpace(out)) != "xyz" {
		check("selfExec.EnvOutput", fmt.Errorf("got %q", out))
		return
	}
	fmt.Println("PASS SelfExecEnv")
}

func testSelfExecDir() {
	cmd := selfCmd("pwd")
	cmd.Dir = os.TempDir()
	out, err := cmd.Output()
	check("selfExec.Dir", err)
	got := string(bytes.TrimSpace(out))
	ok, err := sameDir(got, os.TempDir())
	if err != nil {
		check("selfExec.DirOutputEval", err)
		return
	}
	if !ok {
		check("selfExec.DirOutput", fmt.Errorf("got %q want %q", out, os.TempDir()))
		return
	}
	fmt.Println("PASS SelfExecDir")
}

func testSelfExecContext() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, mustExecutable())
	cmd.Env = append(os.Environ(), "PROBE_CHILD_MODE=sleep")
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		check("selfExec.ContextStart", err)
		return
	}
	io.Copy(io.Discard, stderr)
	err := cmd.Wait()
	if err == nil {
		check("selfExec.ContextWait", fmt.Errorf("expected error"))
		return
	}
	fmt.Println("PASS SelfExecContext")
}

func mustExecutable() string {
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	return exe
}

func sameDir(a, b string) (bool, error) {
	aEval, err := filepath.EvalSymlinks(a)
	if err != nil {
		return false, fmt.Errorf("eval %q: %w", a, err)
	}
	bEval, err := filepath.EvalSymlinks(b)
	if err != nil {
		return false, fmt.Errorf("eval %q: %w", b, err)
	}
	return filepath.Clean(aEval) == filepath.Clean(bEval), nil
}
