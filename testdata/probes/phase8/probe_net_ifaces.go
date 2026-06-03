// Phase 8 probe: net.Interfaces, IPv6, and network topology
//
// Runs under both GOOS=darwin and GOOS=cosmo to compare behavior.
package main

import (
	"fmt"
	"net"
	"os"
	"strings"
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

	testInterfaces()
	testInterfaceByName()
	testInterfaceAddrs()
	testLoopback()
	testIPv6Loopback()
	testDualStack()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll network interface probes PASSED")
}

func testInterfaces() {
	ifaces, err := net.Interfaces()
	if err != nil {
		check("Interfaces", err)
		return
	}
	if len(ifaces) == 0 {
		check("Interfaces", fmt.Errorf("no interfaces found"))
		return
	}
	fmt.Printf("PASS Interfaces: %d interfaces\n", len(ifaces))
	for _, iface := range ifaces {
		addrs, _ := iface.Addrs()
		fmt.Printf("  [%d] %s flags=%v mtu=%d hw=%v addrs=%v\n",
			iface.Index, iface.Name, iface.Flags, iface.MTU, iface.HardwareAddr, addrs)
	}
}

func testInterfaceByName() {
	ifaces, err := net.Interfaces()
	if err != nil {
		check("InterfaceByName/list", err)
		return
	}
	if len(ifaces) == 0 {
		check("InterfaceByName", fmt.Errorf("no interfaces"))
		return
	}
	// Try to find the first interface by name
	target := ifaces[0].Name
	iface, err := net.InterfaceByName(target)
	if err != nil {
		check("InterfaceByName", err)
		return
	}
	if iface.Name != target {
		check("InterfaceByName/name", fmt.Errorf("got %q, want %q", iface.Name, target))
		return
	}
	fmt.Printf("PASS InterfaceByName: %s\n", target)
}

func testInterfaceAddrs() {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		check("InterfaceAddrs", err)
		return
	}
	if len(addrs) == 0 {
		check("InterfaceAddrs", fmt.Errorf("no addresses found"))
		return
	}
	hasLoopback := false
	for _, addr := range addrs {
		if strings.HasPrefix(addr.String(), "127.") || strings.HasPrefix(addr.String(), "::1") {
			hasLoopback = true
		}
	}
	if !hasLoopback {
		check("InterfaceAddrs/loopback", fmt.Errorf("no loopback address found"))
		return
	}
	fmt.Printf("PASS InterfaceAddrs: %d addresses\n", len(addrs))
}

func testLoopback() {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		check("Loopback/listen", err)
		return
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		conn.Write([]byte("loopback_ok"))
		conn.Close()
	}()

	conn, err := net.Dial("tcp4", ln.Addr().String())
	if err != nil {
		check("Loopback/dial", err)
		return
	}
	defer conn.Close()

	buf := make([]byte, 64)
	n, err := conn.Read(buf)
	if err != nil {
		check("Loopback/read", err)
		return
	}
	if string(buf[:n]) != "loopback_ok" {
		check("Loopback/content", fmt.Errorf("got %q", string(buf[:n])))
		return
	}
	fmt.Println("PASS Loopback")
}

func testIPv6Loopback() {
	ln, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		fmt.Printf("SKIP IPv6Loopback: %v\n", err)
		return
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		conn.Write([]byte("ipv6_ok"))
		conn.Close()
	}()

	conn, err := net.Dial("tcp6", ln.Addr().String())
	if err != nil {
		fmt.Printf("SKIP IPv6Loopback/dial: %v\n", err)
		return
	}
	defer conn.Close()

	buf := make([]byte, 64)
	n, err := conn.Read(buf)
	if err != nil {
		check("IPv6Loopback/read", err)
		return
	}
	if string(buf[:n]) != "ipv6_ok" {
		check("IPv6Loopback/content", fmt.Errorf("got %q", string(buf[:n])))
		return
	}
	fmt.Println("PASS IPv6Loopback")
}

func testDualStack() {
	// Try to listen on both IPv4 and IPv6
	ln4, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		check("DualStack/ln4", err)
		return
	}
	defer ln4.Close()

	ln6, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		fmt.Printf("SKIP DualStack: IPv6 not available: %v\n", err)
		return
	}
	defer ln6.Close()

	// Verify both work concurrently
	go func() {
		conn, _ := ln4.Accept()
		if conn != nil {
			conn.Write([]byte("v4"))
			conn.Close()
		}
	}()
	go func() {
		conn, _ := ln6.Accept()
		if conn != nil {
			conn.Write([]byte("v6"))
			conn.Close()
		}
	}()

	conn4, err := net.Dial("tcp4", ln4.Addr().String())
	if err != nil {
		check("DualStack/dial4", err)
		return
	}
	defer conn4.Close()

	conn6, err := net.Dial("tcp6", ln6.Addr().String())
	if err != nil {
		check("DualStack/dial6", err)
		return
	}
	defer conn6.Close()

	buf4 := make([]byte, 64)
	n4, _ := conn4.Read(buf4)
	buf6 := make([]byte, 64)
	n6, _ := conn6.Read(buf6)

	if string(buf4[:n4]) != "v4" || string(buf6[:n6]) != "v6" {
		check("DualStack/content", fmt.Errorf("v4=%q v6=%q", string(buf4[:n4]), string(buf6[:n6])))
		return
	}
	fmt.Println("PASS DualStack")
}
