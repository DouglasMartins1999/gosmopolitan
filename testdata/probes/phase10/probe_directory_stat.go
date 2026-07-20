package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func rawFaccessat(path string) syscall.Errno {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		panic(err)
	}
	_, _, errno := syscall.Syscall(
		syscall.SYS_FACCESSAT,
		^uintptr(99),
		uintptr(unsafe.Pointer(p)),
		0,
	)
	return errno
}

func main() {
	dir, err := os.MkdirTemp("", "probe-directory-stat-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	const contents = "directory stat payload"
	path := dir + "/payload"
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		panic(err)
	}

	fd, err := syscall.Open(dir, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		panic(err)
	}
	if err := syscall.Close(fd); err != nil {
		panic(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		panic(err)
	}
	if info.Size() != int64(len(contents)) {
		panic(fmt.Sprintf("stat size = %d, want %d", info.Size(), len(contents)))
	}
	if errno := rawFaccessat(path); errno != 0 {
		panic(fmt.Sprintf("raw faccessat existing file: %v", errno))
	}
	if errno := rawFaccessat(dir + "/missing"); errno != syscall.ENOENT {
		panic(fmt.Sprintf("raw faccessat missing file = %v, want ENOENT", errno))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		panic(err)
	}
	if len(entries) != 1 || entries[0].Name() != "payload" {
		panic(fmt.Sprintf("readdir = %v", entries))
	}
	if err := os.Remove(path); err != nil {
		panic(fmt.Sprintf("remove file: %v", err))
	}
	if err := os.Remove(dir); err != nil {
		panic(fmt.Sprintf("remove directory: %v", err))
	}
	fmt.Println("PASS directory open, stat size, and readdir")
}
