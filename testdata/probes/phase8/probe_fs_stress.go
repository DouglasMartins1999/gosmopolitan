// Phase 8 probe: filesystem stress (mmap, readdir, rename, symlink, tempfile)
//
// Runs under both GOOS=darwin and GOOS=cosmo to compare behavior.
package main

import (
	"fmt"
	"os"
	"path/filepath"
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

func main() {
	fmt.Printf("GOOS=%s GOARCH=%s\n", os.Getenv("GOOS"), os.Getenv("GOARCH"))

	testMmapFile()
	testMmapAnon()
	testReadDir()
	testRename()
	testSymlink()
	testHardlink()
	testTempDir()
	testOsExecutable()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll filesystem probes PASSED")
}

func testMmapFile() {
	f, err := os.CreateTemp("", "probe_mmap_*")
	if err != nil {
		check("MmapFile/create", err)
		return
	}
	defer os.Remove(f.Name())

	data := []byte("mmap_test_data_12345")
	f.Write(data)
	f.Close()

	f, err = os.Open(f.Name())
	if err != nil {
		check("MmapFile/open", err)
		return
	}
	defer f.Close()

	mapped, err := syscall.Mmap(int(f.Fd()), 0, len(data), syscall.PROT_READ, syscall.MAP_PRIVATE)
	if err != nil {
		check("MmapFile/mmap", err)
		return
	}
	defer syscall.Munmap(mapped)

	if string(mapped) != "mmap_test_data_12345" {
		check("MmapFile/content", fmt.Errorf("got %q", string(mapped)))
		return
	}
	fmt.Println("PASS MmapFile")
}

func testMmapAnon() {
	const size = 4096
	mapped, err := syscall.Mmap(-1, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		check("MmapAnon/mmap", err)
		return
	}
	defer syscall.Munmap(mapped)

	// Write and read back
	copy(mapped, []byte("anon_data"))
	if string(mapped[:9]) != "anon_data" {
		check("MmapAnon/content", fmt.Errorf("got %q", string(mapped[:9])))
		return
	}
	fmt.Println("PASS MmapAnon")
}

func testReadDir() {
	dir, err := os.MkdirTemp("", "probe_readdir_*")
	if err != nil {
		check("ReadDir/tmpdir", err)
		return
	}
	defer os.RemoveAll(dir)

	// Create some files
	for i := 0; i < 50; i++ {
		name := filepath.Join(dir, fmt.Sprintf("file_%03d.txt", i))
		os.WriteFile(name, []byte("data"), 0644)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		check("ReadDir", err)
		return
	}
	if len(entries) != 50 {
		check("ReadDir/count", fmt.Errorf("expected 50, got %d", len(entries)))
		return
	}
	fmt.Printf("PASS ReadDir: %d entries\n", len(entries))
}

func testRename() {
	dir, err := os.MkdirTemp("", "probe_rename_*")
	if err != nil {
		check("Rename/tmpdir", err)
		return
	}
	defer os.RemoveAll(dir)

	oldPath := filepath.Join(dir, "old.txt")
	newPath := filepath.Join(dir, "new.txt")

	os.WriteFile(oldPath, []byte("rename_test"), 0644)
	err = os.Rename(oldPath, newPath)
	if err != nil {
		check("Rename", err)
		return
	}

	_, err = os.Stat(oldPath)
	if err == nil {
		check("Rename/old-exists", fmt.Errorf("old file still exists"))
		return
	}

	data, err := os.ReadFile(newPath)
	if err != nil {
		check("Rename/read-new", err)
		return
	}
	if string(data) != "rename_test" {
		check("Rename/content", fmt.Errorf("got %q", string(data)))
		return
	}
	fmt.Println("PASS Rename")
}

func testSymlink() {
	dir, err := os.MkdirTemp("", "probe_symlink_*")
	if err != nil {
		check("Symlink/tmpdir", err)
		return
	}
	defer os.RemoveAll(dir)

	target := filepath.Join(dir, "target.txt")
	link := filepath.Join(dir, "link.txt")

	os.WriteFile(target, []byte("symlink_data"), 0644)
	err = os.Symlink(target, link)
	if err != nil {
		check("Symlink/create", err)
		return
	}

	readTarget, err := os.Readlink(link)
	if err != nil {
		check("Symlink/readlink", err)
		return
	}
	if readTarget != target {
		check("Symlink/target", fmt.Errorf("got %q, want %q", readTarget, target))
		return
	}

	data, err := os.ReadFile(link)
	if err != nil {
		check("Symlink/read", err)
		return
	}
	if string(data) != "symlink_data" {
		check("Symlink/content", fmt.Errorf("got %q", string(data)))
		return
	}

	// Check Lstat reports symlink
	fi, err := os.Lstat(link)
	if err != nil {
		check("Symlink/lstat", err)
		return
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		check("Symlink/mode", fmt.Errorf("not a symlink"))
		return
	}
	fmt.Println("PASS Symlink")
}

func testHardlink() {
	dir, err := os.MkdirTemp("", "probe_hardlink_*")
	if err != nil {
		check("Hardlink/tmpdir", err)
		return
	}
	defer os.RemoveAll(dir)

	target := filepath.Join(dir, "target.txt")
	link := filepath.Join(dir, "link.txt")

	os.WriteFile(target, []byte("hardlink_data"), 0644)
	err = os.Link(target, link)
	if err != nil {
		check("Hardlink/create", err)
		return
	}

	// Both should have same inode
	var st1, st2 syscall.Stat_t
	syscall.Stat(target, &st1)
	syscall.Stat(link, &st2)
	if st1.Ino != st2.Ino {
		check("Hardlink/inode", fmt.Errorf("different inodes: %d vs %d", st1.Ino, st2.Ino))
		return
	}

	data, err := os.ReadFile(link)
	if err != nil {
		check("Hardlink/read", err)
		return
	}
	if string(data) != "hardlink_data" {
		check("Hardlink/content", fmt.Errorf("got %q", string(data)))
		return
	}
	fmt.Println("PASS Hardlink")
}

func testTempDir() {
	dir, err := os.MkdirTemp("", "probe_tmpdir_*")
	if err != nil {
		check("TempDir/create", err)
		return
	}
	defer os.RemoveAll(dir)

	// Create nested structure
	for i := 0; i < 10; i++ {
		subdir := filepath.Join(dir, fmt.Sprintf("sub_%d", i))
		os.Mkdir(subdir, 0755)
		for j := 0; j < 10; j++ {
			name := filepath.Join(subdir, fmt.Sprintf("file_%d.txt", j))
			os.WriteFile(name, []byte("nested"), 0644)
		}
	}

	// Walk and count
	count := 0
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			count++
		}
		return nil
	})
	if count != 100 {
		check("TempDir/walk", fmt.Errorf("expected 100 files, got %d", count))
		return
	}
	fmt.Printf("PASS TempDir: walked %d files\n", count)
}

func testOsExecutable() {
	exe, err := os.Executable()
	if err != nil {
		// Some platforms may not support this
		fmt.Printf("SKIP OsExecutable: %v\n", err)
		return
	}
	if exe == "" {
		check("OsExecutable", fmt.Errorf("empty executable path"))
		return
	}

	// Check the file exists
	_, err = os.Stat(exe)
	if err != nil {
		check("OsExecutable/stat", err)
		return
	}
	_ = unsafe.Pointer(nil) // avoid unused import
	fmt.Printf("PASS OsExecutable: %s\n", exe)
}
