// Phase 2 probe: Darwin-host mmap on GOOS=cosmo.
//
// This started life as a gap probe when mmap returned ENOSYS. Keep the file
// name for historical continuity, but today it validates that the gap is
// actually closed: file-backed MAP_SHARED mappings must read existing bytes
// and writes through the mapping must be visible via the original fd.
package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	f, err := os.OpenFile("probe_runtime_gap_mmap.tmp", os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		fmt.Println("OPEN err:", err)
		os.Exit(1)
	}
	defer f.Close()
	defer os.Remove(f.Name())

	if _, err := f.Write([]byte("hello-mmap\n")); err != nil {
		fmt.Println("WRITE err:", err)
		os.Exit(1)
	}
	if err := f.Truncate(4096); err != nil {
		fmt.Println("TRUNCATE err:", err)
		os.Exit(1)
	}

	data, err := syscall.Mmap(int(f.Fd()), 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	fmt.Printf("Mmap data=%p err=%v\n", data, err)
	if err != nil {
		fmt.Println("FAIL mmap:", err)
		os.Exit(1)
	}
	defer syscall.Munmap(data)

	if got := string(data[:11]); got != "hello-mmap\n" {
		fmt.Printf("FAIL mmap-content: got=%q want=%q\n", got, "hello-mmap\n")
		os.Exit(1)
	}

	copy(data[:5], []byte("HELLO"))
	if _, err := f.Seek(0, 0); err != nil {
		fmt.Println("FAIL seek:", err)
		os.Exit(1)
	}
	buf := make([]byte, 5)
	if _, err := f.Read(buf); err != nil {
		fmt.Println("FAIL read-back:", err)
		os.Exit(1)
	}
	if string(buf) != "HELLO" {
		fmt.Printf("FAIL mmap-shared-write: got=%q want=%q\n", string(buf), "HELLO")
		os.Exit(1)
	}

	fmt.Println("PASS mmap works on Darwin-host")
}
