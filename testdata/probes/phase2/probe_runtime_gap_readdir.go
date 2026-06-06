// Phase 2 probe: Darwin-host ReadDirent on GOOS=cosmo.
//
// This started life as a gap probe when ReadDirent returned ENOSYS. Keep the
// historical file name, but today it validates that getdirentries64-backed
// translation returns parseable Linux-style dirent records.
package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func main() {
	d, err := os.Open(".")
	if err != nil {
		fmt.Println("OPEN err:", err)
		os.Exit(1)
	}
	defer d.Close()

	buf := make([]byte, 4096)
	n, err := syscall.ReadDirent(int(d.Fd()), buf)
	fmt.Printf("ReadDirent n=%d err=%v\n", n, err)
	if err != nil {
		fmt.Println("FAIL readdir:", err)
		os.Exit(1)
	}
	if n == 0 {
		fmt.Println("FAIL readdir: unexpected eof")
		os.Exit(1)
	}

	entries := parseNames(buf[:n])
	if len(entries) == 0 {
		fmt.Println("FAIL readdir: no parseable entries")
		os.Exit(1)
	}

	foundDot := false
	foundSrc := false
	foundTestdata := false
	for _, name := range entries {
		if name == "." {
			foundDot = true
		}
		if name == "src" {
			foundSrc = true
		}
		if name == "testdata" {
			foundTestdata = true
		}
	}
	if !foundDot {
		fmt.Println("FAIL readdir: missing '.' entry")
		os.Exit(1)
	}
	if !foundSrc || !foundTestdata {
		fmt.Printf("FAIL readdir: expected stable repo entries in %v\n", entries)
		os.Exit(1)
	}

	fmt.Printf("PASS readdir entries=%d\n", len(entries))
}

func parseNames(buf []byte) []string {
	nameOff := int(unsafe.Offsetof(syscall.Dirent{}.Name))
	reclenOff := int(unsafe.Offsetof(syscall.Dirent{}.Reclen))
	var out []string
	for len(buf) > 0 {
		if len(buf) < reclenOff+2 {
			break
		}
		reclen := int(uint16(buf[reclenOff]) | uint16(buf[reclenOff+1])<<8)
		if reclen <= 0 || reclen > len(buf) {
			break
		}
		rec := buf[:reclen]
		buf = buf[reclen:]
		nameBytes := rec[nameOff:]
		end := 0
		for end < len(nameBytes) && nameBytes[end] != 0 {
			end++
		}
		if end > 0 {
			out = append(out, string(nameBytes[:end]))
		}
	}
	return out
}
