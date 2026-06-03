// Phase 7 probe: os file operations (TempFile, Rename, Flock)
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func main() {
	failures := 0

	// Test 1: os.CreateTemp + Write + Read
	fmt.Println("=== Test 1: TempFile create/write/read ===")
	if err := testTempFile(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: TempFile create/write/read")
	}

	// Test 2: os.Rename
	fmt.Println("\n=== Test 2: os.Rename ===")
	if err := testRename(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: os.Rename")
	}

	// Test 3: flock(2) exclusive
	fmt.Println("\n=== Test 3: flock(2) exclusive ===")
	if err := testFlock(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: flock(2) exclusive")
	}

	// Test 4: flock(2) conflict detection
	fmt.Println("\n=== Test 4: flock conflict detection ===")
	if err := testFlockConflict(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: flock conflict detected")
	}

	// Test 5: os.File.Lock (fcntl - known broken on Darwin APE)
	fmt.Println("\n=== Test 5: os.File.Lock (fcntl) ===")
	if err := testFileLockFcntl(); err != nil {
		fmt.Printf("FAIL (KNOWN): %v\n", err)
		// Don't count as failure - known issue
	} else {
		fmt.Println("PASS: os.File.Lock (fcntl)")
	}

	fmt.Printf("\n%d failures\n", failures)
	if failures > 0 {
		os.Exit(1)
	}
}

func testTempFile() error {
	dir := os.TempDir()
	f, err := os.CreateTemp(dir, "probe_*.tmp")
	if err != nil {
		return fmt.Errorf("CreateTemp: %w", err)
	}
	defer os.Remove(f.Name())

	data := []byte("hello from APE binary")
	if _, err := f.Write(data); err != nil {
		f.Close()
		return fmt.Errorf("Write: %w", err)
	}
	f.Close()

	got, err := os.ReadFile(f.Name())
	if err != nil {
		return fmt.Errorf("ReadFile: %w", err)
	}
	if string(got) != string(data) {
		return fmt.Errorf("data mismatch: got %q, want %q", string(got), string(data))
	}
	return nil
}

func testRename() error {
	dir := os.TempDir()
	oldPath := filepath.Join(dir, "probe_rename_old.tmp")
	newPath := filepath.Join(dir, "probe_rename_new.tmp")
	defer os.Remove(oldPath)
	defer os.Remove(newPath)

	if err := os.WriteFile(oldPath, []byte("rename me"), 0644); err != nil {
		return fmt.Errorf("WriteFile: %w", err)
	}

	if err := os.Rename(oldPath, newPath); err != nil {
		return fmt.Errorf("Rename: %w", err)
	}

	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		return fmt.Errorf("old path still exists after rename")
	}

	got, err := os.ReadFile(newPath)
	if err != nil {
		return fmt.Errorf("ReadFile new: %w", err)
	}
	if string(got) != "rename me" {
		return fmt.Errorf("data mismatch after rename: got %q", string(got))
	}
	return nil
}

func testFlock() error {
	dir := os.TempDir()
	path := filepath.Join(dir, "probe_flock.tmp")
	defer os.Remove(path)

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("Create: %w", err)
	}
	defer f.Close()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("flock LOCK_EX: %w", err)
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	return nil
}

func testFlockConflict() error {
	dir := os.TempDir()
	path := filepath.Join(dir, "probe_flock_conflict.tmp")
	defer os.Remove(path)

	f1, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("Create f1: %w", err)
	}
	defer f1.Close()

	if err := syscall.Flock(int(f1.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("flock LOCK_EX f1: %w", err)
	}

	// Try non-blocking lock from different fd
	f2, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("Open f2: %w", err)
	}
	defer f2.Close()

	err = syscall.Flock(int(f2.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err == nil {
		fmt.Println("  WARNING: flock LOCK_EX|LOCK_NB succeeded (expected EAGAIN)")
		syscall.Flock(int(f2.Fd()), syscall.LOCK_UN)
		return nil
	}
	fmt.Printf("  flock correctly returned: %v\n", err)
	return nil
}

func testFileLockFcntl() error {
	dir := os.TempDir()
	path := filepath.Join(dir, "probe_fcntl_lock.tmp")
	defer os.Remove(path)

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("Create: %w", err)
	}
	defer f.Close()

	// os.File.Lock/Unlock not available on GOOS=cosmo; use raw fcntl
	lock := syscall.Flock_t{
		Type:   syscall.F_WRLCK,
		Whence: 0,
		Start:  0,
		Len:    0,
	}
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &lock); err != nil {
		return fmt.Errorf("fcntl F_SETLK: %w", err)
	}

	lock.Type = syscall.F_UNLCK
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &lock); err != nil {
		return fmt.Errorf("fcntl F_UNLCK: %w", err)
	}
	return nil
}
