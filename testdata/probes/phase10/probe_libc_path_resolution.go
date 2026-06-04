// Phase 10 probe: libc-level path resolution and file operations.
//
// Tests the chain that modernc.org/libc transpiled code uses:
// getcwd → path resolution → open → stat → fsync → read/write.
// This is the path that moderncsqlite's unixFullPathname exercises.
package main

import (
	"fmt"
	"os"
	"path/filepath"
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

func main() {
	testRelativePathResolution()
	testAbsoluteFileOperations()
	testDirectoryFsync()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll libc path resolution probes PASSED")
}

func testRelativePathResolution() {
	// Save current dir and create a temp dir
	origDir, err := os.Getwd()
	if err != nil {
		check("RelPath/getwd", err)
		return
	}

	dir, err := os.MkdirTemp("", "probe_relpath_*")
	if err != nil {
		check("RelPath/mkdir", err)
		return
	}
	defer os.RemoveAll(dir)

	// Change to temp dir so getcwd returns it
	if err := os.Chdir(dir); err != nil {
		check("RelPath/chdir", err)
		return
	}
	defer os.Chdir(origDir)

	// Create a file using relative path (this is what SQLite does)
	relPath := "test.db"
	fd, err := syscall.Open(relPath, syscall.O_RDWR|syscall.O_CREAT|syscall.O_CLOEXEC, 0o644)
	if err != nil {
		check("RelPath/open", err)
		return
	}
	defer syscall.Close(fd)

	// Verify the file exists via stat
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		check("RelPath/fstat", err)
		return
	}
	checkf("RelPath/size0", st.Size == 0, "got size %d", st.Size)

	// Write and read back
	data := []byte("relative-path-test")
	if _, err := syscall.Pwrite(fd, data, 0); err != nil {
		check("RelPath/pwrite", err)
		return
	}

	buf := make([]byte, len(data))
	if _, err := syscall.Pread(fd, buf, 0); err != nil {
		check("RelPath/pread", err)
		return
	}
	checkf("RelPath/content", string(buf) == string(data), "got %q want %q", string(buf), string(data))

	// Get absolute path and verify
	absPath := filepath.Join(dir, relPath)
	if _, err := os.Stat(absPath); err != nil {
		check("RelPath/abs-stat", err)
		return
	}

	fmt.Println("PASS RelativePathResolution")
}

func testAbsoluteFileOperations() {
	dir, err := os.MkdirTemp("", "probe_absfile_*")
	if err != nil {
		check("AbsFile/mkdir", err)
		return
	}
	defer os.RemoveAll(dir)

	filePath := filepath.Join(dir, "test.db")

	// Open with absolute path
	fd, err := syscall.Open(filePath, syscall.O_RDWR|syscall.O_CREAT|syscall.O_CLOEXEC, 0o644)
	if err != nil {
		check("AbsFile/open", err)
		return
	}
	defer syscall.Close(fd)

	// statfs on the file
	var sfs syscall.Statfs_t
	if err := syscall.Fstatfs(fd, &sfs); err != nil {
		check("AbsFile/fstatfs", err)
		return
	}
	checkf("AbsFile/bsize", sfs.Bsize > 0, "got bsize %d", sfs.Bsize)

	// ftruncate + write + read
	if err := syscall.Ftruncate(fd, 4096); err != nil {
		check("AbsFile/ftruncate", err)
		return
	}

	data := []byte("absolute-file-test")
	if _, err := syscall.Pwrite(fd, data, 0); err != nil {
		check("AbsFile/pwrite", err)
		return
	}
	if err := syscall.Fsync(fd); err != nil {
		check("AbsFile/fsync", err)
		return
	}

	buf := make([]byte, len(data))
	if _, err := syscall.Pread(fd, buf, 0); err != nil {
		check("AbsFile/pread", err)
		return
	}
	checkf("AbsFile/content", string(buf) == string(data), "got %q want %q", string(buf), string(data))

	fmt.Println("PASS AbsoluteFileOperations")
}

func testDirectoryFsync() {
	dir, err := os.MkdirTemp("", "probe_dirfsync_*")
	if err != nil {
		check("DirFsync/mkdir", err)
		return
	}
	defer os.RemoveAll(dir)

	// Open directory
	dirfd, err := syscall.Open(dir, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		check("DirFsync/open", err)
		return
	}
	defer syscall.Close(dirfd)

	// Create a file in the directory
	filePath := filepath.Join(dir, "test.txt")
	fd, err := syscall.Open(filePath, syscall.O_RDWR|syscall.O_CREAT|syscall.O_CLOEXEC, 0o644)
	if err != nil {
		check("DirFsync/create-file", err)
		return
	}
	syscall.Close(fd)

	// fsync the directory (SQLite does this after creating journal/WAL)
	if err := syscall.Fsync(dirfd); err != nil {
		check("DirFsync/fsync", err)
		return
	}

	// Verify the file exists
	if _, err := os.Stat(filePath); err != nil {
		check("DirFsync/verify", err)
		return
	}

	fmt.Println("PASS DirectoryFsync")
}
