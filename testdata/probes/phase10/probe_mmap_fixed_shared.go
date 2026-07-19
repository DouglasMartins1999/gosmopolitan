package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func fixedMmap(fd int, addr uintptr, length int, prot, flags int) error {
	_, _, errno := syscall.Syscall6(
		syscall.SYS_MMAP,
		addr,
		uintptr(length),
		uintptr(prot),
		uintptr(flags),
		uintptr(fd),
		0,
	)
	if errno != 0 {
		return errno
	}
	return nil
}

func setLock(fd uintptr, typ int16) error {
	lock := syscall.Flock_t{Type: typ, Whence: 0, Start: 0, Len: 1}
	return syscall.FcntlFlock(fd, syscall.F_SETLK, &lock)
}

func main() {
	if !syscall.CosmoHostWindows() {
		fmt.Println("PASS fixed shared mmap uses the native host implementation")
		return
	}
	const regionSize = 64 * 1024
	f, err := os.CreateTemp(".", "probe-mmap-shared-*.db-shm")
	if err != nil {
		panic(err)
	}
	path := f.Name()
	defer os.Remove(path)
	defer f.Close()
	if err := f.Truncate(regionSize); err != nil {
		panic(err)
	}
	f2, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		panic(err)
	}
	defer f2.Close()

	firstShared, err := syscall.Mmap(int(f.Fd()), 0, regionSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		panic(err)
	}
	secondShared, err := syscall.Mmap(int(f2.Fd()), 0, regionSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		panic(err)
	}
	if err := setLock(f.Fd(), syscall.F_WRLCK); err != nil {
		panic(err)
	}
	copy(firstShared, "non-fixed shared mmap")
	if err := setLock(f.Fd(), syscall.F_UNLCK); err != nil {
		panic(err)
	}
	if err := setLock(f2.Fd(), syscall.F_RDLCK); err != nil {
		panic(err)
	}
	if got := string(secondShared[:21]); got != "non-fixed shared mmap" {
		panic(fmt.Sprintf("second non-fixed mapping is stale: %q", got))
	}
	if err := setLock(f2.Fd(), syscall.F_UNLCK); err != nil {
		panic(err)
	}
	if err := syscall.Munmap(firstShared); err != nil {
		panic(err)
	}
	if err := syscall.Munmap(secondShared); err != nil {
		panic(err)
	}

	parent, err := syscall.Mmap(-1, 0, 4*regionSize, syscall.PROT_NONE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		panic(err)
	}
	base := uintptr(unsafe.Pointer(&parent[0]))
	firstAddr := base + regionSize
	secondAddr := base + 2*regionSize
	if err := fixedMmap(int(f.Fd()), firstAddr, regionSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED|syscall.MAP_FIXED); err != nil {
		panic(err)
	}
	if err := fixedMmap(int(f2.Fd()), secondAddr, regionSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED|syscall.MAP_FIXED); err != nil {
		panic(err)
	}
	first := unsafe.Slice((*byte)(unsafe.Pointer(firstAddr)), regionSize)
	second := unsafe.Slice((*byte)(unsafe.Pointer(secondAddr)), regionSize)

	if err := setLock(f.Fd(), syscall.F_WRLCK); err != nil {
		panic(err)
	}
	copy(first, "shared mmap through file locks")
	if err := setLock(f.Fd(), syscall.F_UNLCK); err != nil {
		panic(err)
	}
	if err := setLock(f2.Fd(), syscall.F_RDLCK); err != nil {
		panic(err)
	}
	if got := string(second[:30]); got != "shared mmap through file locks" {
		panic(fmt.Sprintf("second mapping is stale: %q", got))
	}
	if err := setLock(f2.Fd(), syscall.F_UNLCK); err != nil {
		panic(err)
	}

	if err := fixedMmap(-1, firstAddr, regionSize, syscall.PROT_NONE, syscall.MAP_PRIVATE|syscall.MAP_ANON|syscall.MAP_FIXED); err != nil {
		panic(err)
	}
	if err := fixedMmap(-1, secondAddr, regionSize, syscall.PROT_NONE, syscall.MAP_PRIVATE|syscall.MAP_ANON|syscall.MAP_FIXED); err != nil {
		panic(err)
	}
	if err := syscall.Munmap(parent); err != nil {
		panic(err)
	}
	fmt.Println("PASS fixed shared mmap coherence through file locks")
}
