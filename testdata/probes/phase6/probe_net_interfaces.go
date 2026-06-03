// Phase 6 probe: net.Interfaces() real interfaces detection
//
// Tests whether net.Interfaces() returns non-loopback interfaces
// with real IP addresses, not just lo0 with 127.0.0.1.
//
// This is critical for: service discovery, health checks, binding
// to specific interfaces, VPN detection, etc.
package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	ifaces, err := net.Interfaces()
	if err != nil {
		fmt.Printf("FAIL: net.Interfaces() error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Total interfaces: %d\n", len(ifaces))

	var loCount, realCount int
	var firstReal string

	for _, iface := range ifaces {
		fmt.Printf("  Interface: %q flags=%v mtu=%d hwaddr=%v\n",
			iface.Name, iface.Flags, iface.MTU, iface.HardwareAddr)

		addrs, err := iface.Addrs()
		if err != nil {
			fmt.Printf("    Addrs error: %v\n", err)
			continue
		}
		for _, addr := range addrs {
			fmt.Printf("    Addr: %s\n", addr.String())
		}

		if iface.Flags&net.FlagLoopback != 0 {
			loCount++
		} else {
			realCount++
			if firstReal == "" {
				firstReal = iface.Name
			}
		}
	}

	fmt.Printf("\nLoopback: %d, Real: %d\n", loCount, realCount)

	if realCount == 0 {
		fmt.Println("GAP: No real (non-loopback) interfaces found.")
		fmt.Println("IMPACT: Service discovery, health checks, interface binding will fail.")
		fmt.Println("ROOT CAUSE: getifaddrs via dlsym crashes; SIOCGIFCONF via SVC #0x80 fails.")
		os.Exit(1)
	}

	fmt.Printf("PASS: Found %d real interface(s), first: %s\n", realCount, firstReal)
}
