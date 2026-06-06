//go:build cosmo

package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func main() {
	f, err := os.CreateTemp("", "probe_madvise_random_*.db")
	if err != nil {
		fail("create temp file: %v", err)
	}
	defer os.Remove(f.Name())
	defer f.Close()

	const size = 4096
	if err := f.Truncate(size); err != nil {
		fail("truncate temp file: %v", err)
	}

	mapped, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		fail("mmap failed: %v", err)
	}
	defer syscall.Munmap(mapped)

	copy(mapped[:16], []byte("madvise-random\n"))
	_, _, errno := syscall.Syscall(syscall.SYS_MADVISE,
		uintptr(unsafe.Pointer(&mapped[0])),
		uintptr(len(mapped)),
		uintptr(syscall.MADV_RANDOM),
	)
	if errno != 0 && errno != syscall.ENOSYS {
		fail("madvise failed: %v", errno)
	}
	if got := string(mapped[:15]); got != "madvise-random\n" {
		fail("mapped content mismatch: %q", got)
	}
	fmt.Printf("PASS madvise errno=%v size=%d\n", errno, len(mapped))
}
