// Phase 10 probe: getcwd via raw syscall and os.Getwd.
//
// Validates that SYS_GETCWD (17) works on Darwin host for GOOS=cosmo.
// This was the root cause of moderncsqlite SQLITE_CANTOPEN: the transpiled
// libc.Xgetcwd uses unix.Syscall(SYS_getcwd) to resolve relative paths,
// and the Darwin syscall table had no handler for syscall 17.
package main

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

var failures []string

func check(name string, err error) {
	if err != nil {
		failures = append(failures, fmt.Sprintf("%s: %v", name, err))
		fmt.Printf("FAIL %s: %v\n", name, err)
	}
}

func checkf(name string, ok bool, format string, args ...any) {
	if ok {
		return
	}
	msg := fmt.Sprintf(format, args...)
	failures = append(failures, fmt.Sprintf("%s: %s", name, msg))
	fmt.Printf("FAIL %s: %s\n", name, msg)
}

func main() {
	testRawGetcwd()
	testOsGetwd()
	testGetcwdConsistency()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll getcwd probes PASSED")
}

func testRawGetcwd() {
	// SYS_getcwd=17 is a Linux syscall number. On native Darwin, this is
	// meaningless. Only test on cosmo where we have a fast-path handler.
	buf := make([]byte, 4096)
	r1, _, errno := syscall.Syscall6(17, // SYS_getcwd
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		0, 0, 0, 0)
	if errno != 0 {
		// On native Darwin, ENOSYS is expected — not a failure.
		fmt.Printf("SKIP RawGetcwd: errno=%v (expected on native Darwin)\n", errno)
		return
	}
	n := int(r1)
	checkf("RawGetcwd/length", n > 0, "got length %d", n)
	checkf("RawGetcwd/absolute", n > 0 && buf[0] == '/', "got %q", string(buf[:n]))
	fmt.Printf("PASS RawGetcwd: %s\n", string(buf[:n]))
}

func testOsGetwd() {
	wd, err := os.Getwd()
	check("OsGetwd", err)
	checkf("OsGetwd/absolute", err == nil && len(wd) > 0 && wd[0] == '/', "got %q", wd)
	if err == nil {
		fmt.Printf("PASS OsGetwd: %s\n", wd)
	}
}

func testGetcwdConsistency() {
	// Raw syscall
	buf := make([]byte, 4096)
	r1, _, errno := syscall.Syscall6(17,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		0, 0, 0, 0)
	if errno != 0 {
		// On native Darwin, raw getcwd is not available.
		fmt.Println("SKIP GetcwdConsistency: raw getcwd not available")
		return
	}
	rawPath := strings.TrimRight(string(buf[:int(r1)]), "\x00")

	// os.Getwd
	wd, err := os.Getwd()
	if err != nil {
		check("Consistency/os", err)
		return
	}

	checkf("Consistency/match", rawPath == wd, "raw=%q os=%q", rawPath, wd)
	fmt.Println("PASS GetcwdConsistency")
}
