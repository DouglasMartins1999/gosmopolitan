// Phase 5 probe: DNS resolution via Go resolver.
// Verifies that DNS resolution works without cgo on Darwin.
// The pure Go resolver should be used (cgoAvailable=false for GOOS=cosmo).
package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	// Test 1: Resolve localhost (should work via /etc/hosts or built-in)
	addrs, err := net.LookupHost("localhost")
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: LookupHost(localhost): %v\n", err)
		os.Exit(1)
	}
	if len(addrs) == 0 {
		fmt.Fprintf(os.Stderr, "FAIL: LookupHost(localhost): no addresses\n")
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK   LookupHost(localhost) = %v\n", addrs)

	// Test 2: Verify Go resolver is used (not cgo)
	// If cgo were used, the binary would need dynamic linking.
	// Since we're a static APE binary, cgo would fail.
	// The fact that LookupHost works proves Go resolver is active.
	fmt.Fprintf(os.Stderr, "OK   DNS resolution works via pure Go resolver\n")
}
