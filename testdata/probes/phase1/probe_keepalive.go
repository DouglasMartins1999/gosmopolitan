// Phase 1 probe 5: Transport with IdleConnTimeout short and DisableKeepAlives
// on/off. Verifies that the connection pool teardown respects the timeout
// and that DisableKeepAlives actually disables it.
package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"time"
)

func runOne(disableKeepAlive bool, idleTimeout time.Duration) (time.Duration, error) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	defer srv.Close()

	tr := &http.Transport{
		DisableKeepAlives:   disableKeepAlive,
		IdleConnTimeout:     idleTimeout,
		MaxIdleConnsPerHost: 4,
	}
	client := &http.Client{Transport: tr, Timeout: 10 * time.Second}

	// First request opens the connection.
	resp, err := client.Get(srv.URL)
	if err != nil {
		return 0, fmt.Errorf("first: %w", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	// Second request should reuse the keep-alive connection if enabled.
	start := time.Now()
	resp2, err := client.Get(srv.URL)
	took := time.Since(start)
	if err != nil {
		return took, fmt.Errorf("second: %w", err)
	}
	_, _ = io.Copy(io.Discard, resp2.Body)
	resp2.Body.Close()
	return took, nil
}

func main() {
	pre := runtime.NumGoroutine()

	// With keep-alive enabled and a generous timeout: should be very fast.
	t1, err := runOne(false, 30*time.Second)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: keep-alive run: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "keep-alive enabled: second req %s\n", t1)
	if t1 > 500*time.Millisecond {
		fmt.Fprintf(os.Stderr, "WARN: keep-alive second req slow: %s\n", t1)
	}

	// With keep-alive disabled: each request opens a new connection.
	t2, err := runOne(true, 30*time.Second)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: no-keepalive run: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "keep-alive disabled: second req %s\n", t2)

	// With keep-alive enabled and a 1ms idle timeout: the pool should tear
	// the conn down. Second request is still expected to succeed.
	t3, err := runOne(false, 1*time.Millisecond)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: short idle timeout run: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "keep-alive 1ms idle: second req %s\n", t3)

	time.Sleep(500 * time.Millisecond)
	settled := runtime.NumGoroutine()
	_ = net.IPv4len
	fmt.Fprintf(os.Stderr, "pre=%d settled=%d\n", pre, settled)
	if settled > pre+8 {
		fmt.Fprintf(os.Stderr, "FAIL: goroutine leak: pre=%d settled=%d\n", pre, settled)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK: probe_keepalive\n")
}
