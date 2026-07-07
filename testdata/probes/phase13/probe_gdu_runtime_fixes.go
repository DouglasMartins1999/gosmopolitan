// Phase 13 probe: runtime fixes that made dundee/gdu work on GOOS=cosmo
// on the Darwin host.
//
// Validates three regressions that previously made gdu's test suite
// (and gdu-cosmo.com --help) misbehave on the Darwin host:
//
//  1. AT_EACCESS divergence between the syscall and internal/syscall/unix
//     layers. Caused exec.LookPath to reject every binary in $PATH.
//
//  2. sysctlbynameInt32DarwinHost frame layout overlap. The local
//     size_t nout and the int32 out shared the same 4 bytes, so
//     runtime.NumCPU() always returned 0 on the Darwin host and the
//     runtime fell back to "1 cores available".
//
//  3. SYS_STATFS not being handled in the Darwin host path. The Linux
//     gdu pkg/device loop called unix.Statfs on synthetic mountpoints
//     and the call either hung or returned garbage, hanging the
//     pkg/device test suite.
//
// The probe intentionally checks only stable, externally observable
// behavior. It avoids any assumption about private layouts.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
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

func testLookPathBasicBinary() {
	exe, err := os.Executable()
	check("LookPath/executablePath", err)
	if err != nil {
		return
	}
	path, err := exec.LookPath(exe)
	checkf("LookPath/executable", err == nil && path == exe, "got path=%q exe=%q err=%v", path, exe, err)
}

func testLookPathRelative() {
	tmp, err := os.MkdirTemp("", "probe-lookpath-*")
	check("LookPath/mkdir", err)
	if tmp == "" {
		return
	}
	defer os.RemoveAll(tmp)

	exe, err := os.Executable()
	check("LookPath/sourceExecutable", err)
	if err != nil {
		return
	}
	data, err := os.ReadFile(exe)
	check("LookPath/readExecutable", err)
	if err != nil {
		return
	}
	bin := filepath.Join(tmp, "mybin")
	check("LookPath/writeBin", os.WriteFile(bin, data, 0o755))
	check("LookPath/chmod", os.Chmod(bin, 0o755))

	oldPath := os.Getenv("PATH")
	defer func() {
		_ = os.Setenv("PATH", oldPath)
	}()
	_ = os.Setenv("PATH", tmp+string(os.PathListSeparator)+oldPath)

	found, err := exec.LookPath("mybin")
	checkf("LookPath/found", err == nil && found != "", "got path=%q err=%v", found, err)
}

func testNumCPUPositive() {
	n := runtime.NumCPU()
	checkf("NumCPU/positive", n >= 1, "got NumCPU=%d", n)
}

func testNumCPUConverges() {
	first := runtime.NumCPU()
	for i := 0; i < 5; i++ {
		cur := runtime.NumCPU()
		checkf("NumCPU/stable", cur == first, "got cur=%d first=%d", cur, first)
	}
}

func testStatfsExistingPath() {
	var st syscall.Statfs_t
	err := syscall.Statfs("/tmp", &st)
	checkf("Statfs/tmp", err == nil, "got err=%v", err)
	if err == nil {
		checkf("Statfs/tmp_bsize", st.Bsize > 0, "got Bsize=%d", st.Bsize)
		checkf("Statfs/tmp_frsize", st.Frsize > 0, "got Frsize=%d", st.Frsize)
		checkf("Statfs/tmp_namelen", st.Namelen > 0, "got Namelen=%d", st.Namelen)
	}
}

func testStatfsMissingPath() {
	var st syscall.Statfs_t
	err := syscall.Statfs("/this/path/should/not/exist/anywhere/please/probe", &st)
	checkf("Statfs/missing", err != nil, "expected error, got nil")
	checkf("Statfs/missing_enoent", errors.Is(err, syscall.ENOENT), "expected ENOENT, got %v", err)
}

func main() {
	testLookPathBasicBinary()
	testLookPathRelative()
	testNumCPUPositive()
	testNumCPUConverges()

	if runtime.GOOS == "cosmo" {
		testStatfsExistingPath()
		testStatfsMissingPath()
	} else {
		fmt.Println("SKIP statfs probes on GOOS=" + runtime.GOOS)
	}

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll phase13 (gdu runtime fixes) probes PASSED")
}
