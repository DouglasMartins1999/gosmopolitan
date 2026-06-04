// Phase 9 probe: self-exec via os.Args[0] and os.Executable()
//
// This is a critical probe for Cosmopolitan APE binaries because
// self-exec requires the APE loader wrapper on Darwin host.
// Tests helper process pattern used by stdlib tests and real projects.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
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

	testSelfExecArgs0()
	testSelfExecExecutable()
	testSelfExecEnvMinimal()
	testSelfExecEnvInherited()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll self-exec probes PASSED")
}

func runChild(mode string) {
	switch mode {
	case "echo":
		fmt.Print("child-ok")
	case "env":
		fmt.Print(os.Getenv("PROBE_VALUE"))
	case "args":
		fmt.Print(strings.Join(os.Args[1:], ","))
	}
	os.Exit(0)
}

func selfCmd(mode string, useArgs0 bool) *exec.Cmd {
	var cmd *exec.Cmd
	if useArgs0 {
		cmd = exec.Command(os.Args[0])
	} else {
		exe, err := os.Executable()
		if err != nil {
			panic(err)
		}
		cmd = exec.Command(exe)
	}
	cmd.Env = append(os.Environ(), "PROBE_CHILD_MODE="+mode)
	return cmd
}

func testSelfExecArgs0() {
	cmd := selfCmd("echo", true)
	out, err := cmd.Output()
	check("SelfExecArgs0", err)
	if err == nil && string(out) != "child-ok" {
		check("SelfExecArgs0/output", fmt.Errorf("got %q", string(out)))
	}
	if err == nil {
		fmt.Println("PASS SelfExecArgs0")
	}
}

func testSelfExecExecutable() {
	cmd := selfCmd("echo", false)
	out, err := cmd.Output()
	check("SelfExecExecutable", err)
	if err == nil && string(out) != "child-ok" {
		check("SelfExecExecutable/output", fmt.Errorf("got %q", string(out)))
	}
	if err == nil {
		fmt.Println("PASS SelfExecExecutable")
	}
}

func testSelfExecEnvMinimal() {
	cmd := selfCmd("env", true)
	cmd.Env = []string{"PROBE_CHILD_MODE=env", "PROBE_VALUE=minimal_ok"}
	out, err := cmd.Output()
	check("SelfExecEnvMinimal", err)
	if err == nil && string(out) != "minimal_ok" {
		check("SelfExecEnvMinimal/output", fmt.Errorf("got %q", string(out)))
	}
	if err == nil {
		fmt.Println("PASS SelfExecEnvMinimal")
	}
}

func testSelfExecEnvInherited() {
	cmd := selfCmd("env", true)
	cmd.Env = append(cmd.Env, "PROBE_VALUE=inherited_ok")
	out, err := cmd.Output()
	check("SelfExecEnvInherited", err)
	if err == nil && string(out) != "inherited_ok" {
		check("SelfExecEnvInherited/output", fmt.Errorf("got %q", string(out)))
	}
	if err == nil {
		fmt.Println("PASS SelfExecEnvInherited")
	}
}
