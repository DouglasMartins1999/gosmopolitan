package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

func mprotect(b []byte, prot int) error {
	_, _, errno := syscall.Syscall(
		syscall.SYS_MPROTECT,
		uintptr(unsafe.Pointer(&b[0])),
		uintptr(len(b)),
		uintptr(prot),
	)
	if errno != 0 {
		return errno
	}
	return nil
}

func main() {
	const size = 64 * 1024
	b, err := syscall.Mmap(-1, 0, size, syscall.PROT_NONE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		panic(err)
	}
	if err := mprotect(b, syscall.PROT_READ|syscall.PROT_WRITE); err != nil {
		panic(err)
	}
	b[0] = 0x2a
	b[len(b)-1] = 0x7f
	if b[0] != 0x2a || b[len(b)-1] != 0x7f {
		panic("committed mapping did not retain writes")
	}
	if err := mprotect(b, syscall.PROT_READ); err != nil {
		panic(err)
	}
	if err := syscall.Munmap(b); err != nil {
		panic(err)
	}
	fmt.Println("PASS mmap reserve, commit, protect, and unmap")
}
