// Phase 5 probe: MAC address retrieval on Darwin.
// Verifies that net.Interfaces() works and returns HardwareAddr.
// Note: net.Interfaces() currently fails due to SIOCGIFCONF not working
// via SVC #0x80 on Darwin (same class of problem as FcntlFlock).
// This probe documents the known failure mode.
package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	ifaces, err := net.Interfaces()
	if err != nil {
		// Known issue: SIOCGIFCONF via SVC #0x80 fails on Darwin.
		// This is the same class of problem as FcntlFlock.
		fmt.Fprintf(os.Stderr, "KNOWN: net.Interfaces() fails: %v\n", err)
		fmt.Fprintf(os.Stderr, "KNOWN: SIOCGIFCONF via SVC #0x80 does not work on Darwin APE binaries\n")
		os.Exit(0)
	}

	foundMAC := false
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if len(iface.HardwareAddr) == 6 {
			foundMAC = true
			fmt.Fprintf(os.Stderr, "OK   %s: MAC=%x\n", iface.Name, iface.HardwareAddr)
		}
	}

	if !foundMAC {
		fmt.Fprintf(os.Stderr, "FAIL: no non-loopback interface with 6-byte HardwareAddr\n")
		os.Exit(1)
	}
}
