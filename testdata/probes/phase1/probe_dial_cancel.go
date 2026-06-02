// Phase 1 probe 6: net.Dial("tcp") canceled by ctx.Done() before connect
// completes. Connects to a non-routable address (TEST-NET-1, 192.0.2.1) so
// the connect would otherwise block for many seconds; we cancel after 50ms
// and expect a quick error.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"runtime"
	"time"
)

func main() {
	pre := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	d := net.Dialer{}
	start := time.Now()
	conn, err := d.DialContext(ctx, "tcp", "192.0.2.1:443")
	took := time.Since(start)
	if conn != nil {
		conn.Close()
	}
	if err == nil {
		fmt.Fprintf(os.Stderr, "FAIL: dial succeeded unexpectedly in %s\n", took)
		os.Exit(1)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		// On some platforms the dialer can return a different error after
		// the context fires. Accept the family but require a non-nil err.
		fmt.Fprintf(os.Stderr, "INFO: dial err = %v (not DeadlineExceeded but acceptable)\n", err)
	}
	if took > 2*time.Second {
		fmt.Fprintf(os.Stderr, "FAIL: dial cancellation took %s, expected < 2s\n", took)
		os.Exit(1)
	}

	time.Sleep(500 * time.Millisecond)
	settled := runtime.NumGoroutine()
	fmt.Fprintf(os.Stderr, "pre=%d settled=%d took=%s err=%v\n", pre, settled, took, err)
	if settled > pre+8 {
		fmt.Fprintf(os.Stderr, "FAIL: goroutine leak: pre=%d settled=%d\n", pre, settled)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK: probe_dial_cancel\n")
}
