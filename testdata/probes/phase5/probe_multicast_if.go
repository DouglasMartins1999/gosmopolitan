// Phase 5 probe: IP_MULTICAST_IF setsockopt on Darwin.
// Verifies that SetsockoptIPMreqn sends 4-byte int on Darwin,
// not the full 12-byte IPMreqn struct.
package main

import (
	"fmt"
	"net"
	"os"
	"syscall"
)

func main() {
	// Create a UDP socket
	conn, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: ListenPacket: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	raw, err := conn.(*net.UDPConn).SyscallConn()
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: SyscallConn: %v\n", err)
		os.Exit(1)
	}

	// Set IP_MULTICAST_IF to interface index 0 (default)
	var serr error
	raw.Control(func(fd uintptr) {
		mreq := &syscall.IPMreqn{Ifindex: 0}
		serr = syscall.SetsockoptIPMreqn(int(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF, mreq)
	})
	if serr != nil {
		fmt.Fprintf(os.Stderr, "FAIL: SetsockoptIPMreqn(IP_MULTICAST_IF): %v\n", serr)
		os.Exit(1)
	}

	// Verify by reading back — on Darwin IP_MULTICAST_IF returns the interface index
	var val int
	raw.Control(func(fd uintptr) {
		val, serr = syscall.GetsockoptInt(int(fd), syscall.IPPROTO_IP, 0x42) // IP_MULTICAST_IFINDEX on Darwin
	})
	if serr != nil {
		// Try Linux value as fallback
		raw.Control(func(fd uintptr) {
			val, serr = syscall.GetsockoptInt(int(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF)
		})
	}
	if serr != nil {
		fmt.Fprintf(os.Stderr, "FAIL: GetsockoptInt(IP_MULTICAST_IF): %v\n", serr)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "OK   IP_MULTICAST_IF = %d\n", val)
}
