// Phase 10 probe: host filesystem syscall chain used by SQLite-style file DBs.
//
// Exercises the path that previously regressed on Darwin host for GOOS=cosmo:
// *at calls, fstat/fstatfs, pwrite/pread, ftruncate, fsync, and file-backed mmap.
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
	testHostFSChain()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll host filesystem syscall probes PASSED")
}

func testHostFSChain() {
	dir, err := os.MkdirTemp("", "probe_hostfs_*")
	if err != nil {
		check("HostFS/tmpdir", err)
		return
	}
	defer os.RemoveAll(dir)

	filePath := filepath.Join(dir, "dbfile.sqlite")
	relName := filepath.Base(filePath)

	dirfd, err := syscall.Open(dir, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		check("HostFS/open-dir", err)
		return
	}
	defer syscall.Close(dirfd)

	if err := accessAt(dirfd, dir, relName); err == nil {
		check("HostFS/faccessat-missing", fmt.Errorf("expected ENOENT before create"))
		return
	}

	fd, err := openAt(dirfd, dir, relName, syscall.O_RDWR|syscall.O_CREAT|syscall.O_CLOEXEC, 0o644)
	if err != nil {
		check("HostFS/openat-file", err)
		return
	}
	defer syscall.Close(fd)

	if err := accessAt(dirfd, dir, relName); err != nil {
		check("HostFS/faccessat-created", err)
		return
	}

	var stAt syscall.Stat_t
	if err := statAt(dirfd, dir, relName, &stAt); err != nil {
		check("HostFS/fstatat", err)
		return
	}
	checkf("HostFS/fstatat-size0", stAt.Size == 0, "got size %d want 0", stAt.Size)

	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		check("HostFS/fstat", err)
		return
	}
	checkf("HostFS/fstat-size0", st.Size == 0, "got size %d want 0", st.Size)
	checkf("HostFS/fstat-mode", st.Mode&0777 == 0644, "got mode %04o want 0644", st.Mode&0777)
	checkf("HostFS/fstat-nlink", st.Nlink >= 1, "got nlink %d want >=1", st.Nlink)

	var sfs syscall.Statfs_t
	if err := syscall.Fstatfs(fd, &sfs); err != nil {
		check("HostFS/fstatfs", err)
		return
	}
	checkf("HostFS/fstatfs-bsize", sfs.Bsize > 0, "got bsize %d", sfs.Bsize)

	data := []byte("hello-hostfs")
	if _, err := syscall.Pwrite(fd, data, 0); err != nil {
		check("HostFS/pwrite", err)
		return
	}

	if err := syscall.Ftruncate(fd, 4096); err != nil {
		check("HostFS/ftruncate", err)
		return
	}

	if err := syscall.Fsync(fd); err != nil {
		check("HostFS/fsync-file", err)
		return
	}

	mapped, err := syscall.Mmap(fd, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		check("HostFS/mmap-file", err)
		return
	}
	defer syscall.Munmap(mapped)
	checkf("HostFS/mmap-content", string(mapped[:len(data)]) == string(data), "got %q want %q", string(mapped[:len(data)]), string(data))

	buf := make([]byte, len(data))
	if _, err := syscall.Pread(fd, buf, 0); err != nil {
		check("HostFS/pread", err)
		return
	}
	checkf("HostFS/pread-content", string(buf) == string(data), "got %q want %q", string(buf), string(data))

	if err := syscall.Fsync(dirfd); err != nil {
		check("HostFS/fsync-dir", err)
		return
	}

	fmt.Println("PASS HostFSChain")
}
