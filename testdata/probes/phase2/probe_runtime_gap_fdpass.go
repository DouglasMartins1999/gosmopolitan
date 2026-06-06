// Phase 2 probe: Darwin-host SCM_RIGHTS on GOOS=cosmo.
//
// This started life as a gap probe when ancillary data on Unix sockets did
// not cross the Darwin-host boundary. Keep the file name for continuity, but
// today it validates actual FD transfer end-to-end: SendmsgN, Recvmsg,
// ParseSocketControlMessage and ParseUnixRights must produce a readable fd.
package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		fmt.Println("SOCKETPAIR err:", err)
		os.Exit(1)
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])

	dummyFile, err := os.OpenFile("probe_runtime_gap_fdpass.tmp", os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		fmt.Println("DUMMY OPEN err:", err)
		os.Exit(1)
	}
	defer dummyFile.Close()
	defer os.Remove(dummyFile.Name())
	if _, err := dummyFile.WriteString("hello-fdpass\n"); err != nil {
		fmt.Println("DUMMY WRITE err:", err)
		os.Exit(1)
	}
	if _, err := dummyFile.Seek(0, 0); err != nil {
		fmt.Println("DUMMY SEEK err:", err)
		os.Exit(1)
	}

	// Build a single-element oob with SCM_RIGHTS for dummyFile.Fd().
	oob := syscall.UnixRights(int(dummyFile.Fd()))

	// Try a zero-length sendmsg with the oob.
	n, err := syscall.SendmsgN(fds[0], nil, oob, nil, 0)
	fmt.Printf("SendmsgN n=%d err=%v\n", n, err)
	if err != nil {
		fmt.Println("FAIL sendmsg:", err)
		os.Exit(1)
	}

	data := make([]byte, 1)
	oobBuf := make([]byte, 128)
	n, oobn, flags, _, err := syscall.Recvmsg(fds[1], data, oobBuf, 0)
	fmt.Printf("Recvmsg n=%d oobn=%d flags=%d err=%v\n", n, oobn, flags, err)
	if err != nil {
		fmt.Println("FAIL recvmsg:", err)
		os.Exit(1)
	}

	msgs, err := syscall.ParseSocketControlMessage(oobBuf[:oobn])
	if err != nil {
		fmt.Println("FAIL parse-scm:", err)
		os.Exit(1)
	}
	if len(msgs) == 0 {
		fmt.Println("FAIL recvmsg: no control messages")
		os.Exit(1)
	}

	foundReadableFD := false
	for i, msg := range msgs {
		rights, err := syscall.ParseUnixRights(&msg)
		fmt.Printf("SCM[%d] level=%d type=%d rights=%v err=%v\n", i, msg.Header.Level, msg.Header.Type, rights, err)
		if err != nil {
			continue
		}
		for _, fd := range rights {
			buf := make([]byte, 16)
			n, err := syscall.Read(fd, buf)
			_ = syscall.Close(fd)
			if err == nil && string(buf[:n]) == "hello-fdpass\n" {
				foundReadableFD = true
			}
		}
	}

	if !foundReadableFD {
		fmt.Println("FAIL fdpass: no readable transferred fd found")
		os.Exit(1)
	}

	fmt.Println("PASS fdpass works on Darwin-host")
}
