// Phase 2 probe: documents that Mmap is not implemented in the
// Darwin-host side of the cosmo runtime. The cosmo Mmap() function
// delegates to mapper.Mmap which calls the mmap(2) syscall; the
// Darwin-host side currently returns ENOSYS for that path.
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

	if _, err := f.Write([]byte("hello")); err != nil {
		fmt.Println("WRITE err:", err)
		os.Exit(1)
	}

	data, err := syscall.Mmap(int(f.Fd()), 0, 4096, syscall.PROT_READ, syscall.MAP_SHARED)
	fmt.Printf("Mmap data=%p err=%v\n", data, err)
	if err == syscall.ENOSYS {
		fmt.Println("GAP: syscall.Mmap returns ENOSYS on Darwin-host. mmap(2) is required for shared memory, fast file I/O, and most anonymous mappings.")
		os.Exit(0)
	}
	if err != nil {
		fmt.Println("UNEXPECTED err:", err)
		os.Exit(1)
	}
	fmt.Println("UNEXPECTED: Mmap returned without error; data=", &data[0])
	_ = syscall.Munmap(data)
	os.Exit(2)
}
