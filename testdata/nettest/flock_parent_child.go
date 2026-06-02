package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--child" {
		childMain()
		return
	}

	// Create a temp file
	f, err := os.CreateTemp("", "flock_test")
	if err != nil {
		fmt.Fprintf(os.Stderr, "CreateTemp: %v\n", err)
		os.Exit(1)
	}
	path := f.Name()
	defer os.Remove(path)

	// Write something
	f.Write([]byte("test"))
	fd := int(f.Fd())
	fmt.Fprintf(os.Stderr, "[parent] fd=%d path=%s\n", fd, path)

	// Lock the file
	var flock syscall.Flock_t
	flock.Type = syscall.F_WRLCK
	flock.Whence = 0
	flock.Start = 0
	flock.Len = 0
	err = syscall.FcntlFlock(uintptr(fd), syscall.F_SETLK, &flock)
	fmt.Fprintf(os.Stderr, "[parent] F_SETLK: err=%v\n", err)

	// Verify lock with F_GETLK
	var check syscall.Flock_t
	check.Type = syscall.F_WRLCK
	check.Whence = 0
	check.Start = 0
	check.Len = 0
	err = syscall.FcntlFlock(uintptr(fd), syscall.F_GETLK, &check)
	fmt.Fprintf(os.Stderr, "[parent] F_GETLK: err=%v type=%d pid=%d\n", err, check.Type, check.Pid)

	// Spawn child process that inherits the fd
	cmd := exec.Command(os.Args[0], "--child", fmt.Sprintf("%d", fd), path)
	cmd.ExtraFiles = []*os.File{f} // fd 3 in child
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	fmt.Fprintf(os.Stderr, "[parent] child err=%v\n", err)

	// After child exits, verify lock still held by parent
	check2 := syscall.Flock_t{Type: syscall.F_WRLCK, Whence: 0, Start: 0, Len: 0}
	err = syscall.FcntlFlock(uintptr(fd), syscall.F_GETLK, &check2)
	fmt.Fprintf(os.Stderr, "[parent] F_GETLK after child: err=%v type=%d pid=%d\n", err, check2.Type, check2.Pid)

	// Unlock
	flock.Type = syscall.F_UNLCK
	err = syscall.FcntlFlock(uintptr(fd), syscall.F_SETLK, &flock)
	fmt.Fprintf(os.Stderr, "[parent] F_UNLCK: err=%v\n", err)

	f.Close()
}

func childMain() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "[child] usage: --child fd path\n")
		os.Exit(1)
	}
	fd, _ := strconv.Atoi(os.Args[2])
	path := os.Args[3]
	fmt.Fprintf(os.Stderr, "[child] fd=%d path=%s\n", fd, path)

	// Try to lock (should fail - parent holds it)
	var flock syscall.Flock_t
	flock.Type = syscall.F_WRLCK
	flock.Whence = 0
	flock.Start = 0
	flock.Len = 0
	err := syscall.FcntlFlock(uintptr(fd), syscall.F_SETLK, &flock)
	fmt.Fprintf(os.Stderr, "[child] F_SETLK (should fail): err=%v\n", err)

	// Check who holds the lock
	var check syscall.Flock_t
	check.Type = syscall.F_WRLCK
	check.Whence = 0
	check.Start = 0
	check.Len = 0
	err = syscall.FcntlFlock(uintptr(fd), syscall.F_GETLK, &check)
	fmt.Fprintf(os.Stderr, "[child] F_GETLK: err=%v type=%d pid=%d\n", err, check.Type, check.Pid)

	_ = path
}
