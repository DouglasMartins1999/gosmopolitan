package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// Purpose: Verify that FcntlFlock(F_SETLK) actually holds a POSIX lock in the Darwin kernel.
// Expected: Child process should see parent's lock (F_GETLK reports conflict, F_SETLK fails).
// Actual: Child process sees no lock (F_GETLK reports F_UNLCK, F_SETLK succeeds).
//
// This probe definitively proves that F_SETLK returns success but does not apply the lock.
// Root cause is under investigation; likely in the Cosmopolitan APE binary's interaction
// with Darwin's fcntl(F_SETLK) syscall.
//
// Run: go build -o flock_gate.com flock_gate.go && ./flock_gate.com
// Pass: child F_SETLK fails with EAGAIN and F_GETLK reports parent's lock.
// Fail: child F_SETLK succeeds and F_GETLK reports F_UNLCK.

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--child" {
		childMain()
		os.Exit(0)
	}

	f, err := os.CreateTemp("", "flock_gate")
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: CreateTemp: %v\n", err)
		os.Exit(2)
	}
	path := f.Name()
	defer os.Remove(path)
	defer f.Close()

	f.Write([]byte("gate test"))
	fd := f.Fd()

	flock := syscall.Flock_t{
		Type:   syscall.F_WRLCK,
		Whence: 0,
		Start:  0,
		Len:    0,
	}
	if err := syscall.FcntlFlock(fd, syscall.F_SETLK, &flock); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: parent F_SETLK: %v\n", err)
		os.Exit(2)
	}

	cmd := exec.Command(os.Args[0], "--child")
	cmd.ExtraFiles = []*os.File{f}
	out, err := cmd.CombinedOutput()
	if len(out) > 0 {
		fmt.Fprintf(os.Stderr, "%s", out)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: child: %v\n", err)
		os.Exit(1)
	}

	flock.Type = syscall.F_UNLCK
	syscall.FcntlFlock(fd, syscall.F_SETLK, &flock)
	fmt.Fprintf(os.Stderr, "PASS\n")
}

func childMain() {
	fd := 3

	// F_GETLK: should report parent's lock
	check := syscall.Flock_t{
		Type:   syscall.F_WRLCK,
		Whence: 0,
		Start:  0,
		Len:    0,
	}
	if err := syscall.FcntlFlock(uintptr(fd), syscall.F_GETLK, &check); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: child F_GETLK: %v\n", err)
		os.Exit(1)
	}
	if check.Type == syscall.F_UNLCK {
		fmt.Fprintf(os.Stderr, "FAIL: child F_GETLK reports F_UNLCK (expected conflict)\n")
		os.Exit(1)
	}

	// F_SETLK: should fail (parent holds lock)
	flock := syscall.Flock_t{
		Type:   syscall.F_WRLCK,
		Whence: 0,
		Start:  0,
		Len:    0,
	}
	err := syscall.FcntlFlock(uintptr(fd), syscall.F_SETLK, &flock)
	if err == nil {
		fmt.Fprintf(os.Stderr, "FAIL: child F_SETLK succeeded (expected EAGAIN)\n")
		os.Exit(1)
	}
}
