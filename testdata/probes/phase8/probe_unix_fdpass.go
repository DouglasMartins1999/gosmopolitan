// Phase 8 probe: Unix sockets and SCM_RIGHTS FD passing
//
// Runs under both GOOS=darwin and GOOS=cosmo to compare behavior.
package main

import (
	"fmt"
	"net"
	"os"
	"syscall"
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

	testUnixStream()
	testUnixDatagram()
	testSCMRights()
	testSCMRightsMultipleFDs()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll Unix socket probes PASSED")
}

func testUnixStream() {
	dir, err := os.MkdirTemp("", "probe_unix_*")
	if err != nil {
		check("UnixStream/tmpdir", err)
		return
	}
	defer os.RemoveAll(dir)
	path := dir + "/sock"

	ln, err := net.Listen("unix", path)
	if err != nil {
		check("UnixStream/listen", err)
		return
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		conn.Write([]byte("hello"))
		conn.Close()
	}()

	conn, err := net.Dial("unix", path)
	if err != nil {
		check("UnixStream/dial", err)
		return
	}
	defer conn.Close()

	buf := make([]byte, 64)
	n, err := conn.Read(buf)
	if err != nil {
		check("UnixStream/read", err)
		return
	}
	if string(buf[:n]) != "hello" {
		check("UnixStream/content", fmt.Errorf("got %q", string(buf[:n])))
		return
	}
	fmt.Println("PASS UnixStream")
}

func testUnixDatagram() {
	dir, err := os.MkdirTemp("", "probe_unixdg_*")
	if err != nil {
		check("UnixDatagram/tmpdir", err)
		return
	}
	defer os.RemoveAll(dir)
	path := dir + "/dgram"

	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_DGRAM, 0)
	if err != nil {
		check("UnixDatagram/socketpair", err)
		return
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])

	msg := []byte("datagram_test")
	_, err = syscall.Write(fds[0], msg)
	if err != nil {
		check("UnixDatagram/write", err)
		return
	}

	buf := make([]byte, 64)
	n, err := syscall.Read(fds[1], buf)
	if err != nil {
		check("UnixDatagram/read", err)
		return
	}
	if string(buf[:n]) != "datagram_test" {
		check("UnixDatagram/content", fmt.Errorf("got %q", string(buf[:n])))
		return
	}
	fmt.Println("PASS UnixDatagram")
	_ = path
}

func testSCMRights() {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		check("SCMRights/socketpair", err)
		return
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])

	// Create a pipe to pass as FD
	var pipeFds [2]int
	err = syscall.Pipe(pipeFds[:])
	if err != nil {
		check("SCMRights/pipe", err)
		return
	}
	defer syscall.Close(pipeFds[0])
	defer syscall.Close(pipeFds[1])

	// Write data to the pipe
	testData := []byte("fd_pass_test")
	_, err = syscall.Write(pipeFds[1], testData)
	if err != nil {
		check("SCMRights/pipe-write", err)
		return
	}

	// Send the read end of the pipe via SCM_RIGHTS
	rights := syscall.UnixRights(pipeFds[0])
	_, err = syscall.SendmsgN(fds[0], nil, rights, nil, 0)
	if err != nil {
		check("SCMRights/sendmsg", err)
		return
	}

	// Receive the FD
	buf := make([]byte, 32)
	oob := make([]byte, syscall.CmsgSpace(4))
	_, _, _, _, err = syscall.Recvmsg(fds[1], buf, oob, 0)
	if err != nil {
		check("SCMRights/recvmsg", err)
		return
	}

	msgs, err := syscall.ParseSocketControlMessage(oob)
	if err != nil {
		check("SCMRights/parse", err)
		return
	}
	if len(msgs) == 0 {
		check("SCMRights", fmt.Errorf("no control messages received"))
		return
	}

	passthroughFDs, err := syscall.ParseUnixRights(&msgs[0])
	if err != nil {
		check("SCMRights/rights", err)
		return
	}
	if len(passthroughFDs) == 0 {
		check("SCMRights", fmt.Errorf("no FDs received"))
		return
	}

	// Read from the passed FD
	receivedBuf := make([]byte, 64)
	n, err := syscall.Read(passthroughFDs[0], receivedBuf)
	if err != nil {
		check("SCMRights/read-passthrough", err)
		return
	}
	syscall.Close(passthroughFDs[0])

	if string(receivedBuf[:n]) != "fd_pass_test" {
		check("SCMRights/content", fmt.Errorf("got %q", string(receivedBuf[:n])))
		return
	}
	fmt.Println("PASS SCMRights")
}

func testSCMRightsMultipleFDs() {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		check("SCMRightsMulti/socketpair", err)
		return
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])

	// Create two pipes
	var pipe1 [2]int
	err = syscall.Pipe(pipe1[:])
	if err != nil {
		check("SCMRightsMulti/pipe1", err)
		return
	}
	defer syscall.Close(pipe1[0])
	defer syscall.Close(pipe1[1])

	var pipe2 [2]int
	err = syscall.Pipe(pipe2[:])
	if err != nil {
		check("SCMRightsMulti/pipe2", err)
		return
	}
	defer syscall.Close(pipe2[0])
	defer syscall.Close(pipe2[1])

	// Write different data to each pipe
	syscall.Write(pipe1[1], []byte("pipe1_data"))
	syscall.Write(pipe2[1], []byte("pipe2_data"))

	// Send both read ends via SCM_RIGHTS
	rights := syscall.UnixRights(pipe1[0], pipe2[0])
	_, err = syscall.SendmsgN(fds[0], nil, rights, nil, 0)
	if err != nil {
		check("SCMRightsMulti/sendmsg", err)
		return
	}

	// Receive
	buf := make([]byte, 32)
	oob := make([]byte, syscall.CmsgSpace(8))
	_, _, _, _, err = syscall.Recvmsg(fds[1], buf, oob, 0)
	if err != nil {
		check("SCMRightsMulti/recvmsg", err)
		return
	}

	msgs, err := syscall.ParseSocketControlMessage(oob)
	if err != nil {
		check("SCMRightsMulti/parse", err)
		return
	}
	if len(msgs) == 0 {
		check("SCMRightsMulti", fmt.Errorf("no control messages"))
		return
	}

	passthroughFDs, err := syscall.ParseUnixRights(&msgs[0])
	if err != nil {
		check("SCMRightsMulti/rights", err)
		return
	}
	if len(passthroughFDs) < 2 {
		check("SCMRightsMulti", fmt.Errorf("expected 2 FDs, got %d", len(passthroughFDs)))
		return
	}

	// Read from both
	buf1 := make([]byte, 64)
	n1, err := syscall.Read(passthroughFDs[0], buf1)
	if err != nil {
		check("SCMRightsMulti/read1", err)
		return
	}
	buf2 := make([]byte, 64)
	n2, err := syscall.Read(passthroughFDs[1], buf2)
	if err != nil {
		check("SCMRightsMulti/read2", err)
		return
	}
	syscall.Close(passthroughFDs[0])
	syscall.Close(passthroughFDs[1])

	if string(buf1[:n1]) != "pipe1_data" || string(buf2[:n2]) != "pipe2_data" {
		check("SCMRightsMulti/content", fmt.Errorf("got %q and %q", string(buf1[:n1]), string(buf2[:n2])))
		return
	}
	fmt.Println("PASS SCMRightsMultipleFDs")
}
