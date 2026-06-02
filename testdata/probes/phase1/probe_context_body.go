// Phase 1 probe 3: context.WithTimeout cutting an http.Request in loopback
// before the body is fully drained. The handler deliberately stalls; the
// context cancels mid-flight, and we expect a quick error with no leak.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"time"
)

func main() {
	stall := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-stall:
		case <-r.Context().Done():
		}
		_, _ = io.WriteString(w, "late")
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: NewRequest: %v\n", err)
		os.Exit(1)
	}
	pre := runtime.NumGoroutine()
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	took := time.Since(start)
	close(stall)

	if err == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		fmt.Fprintf(os.Stderr, "FAIL: expected cancellation error, got status=%d in %s\n", resp.StatusCode, took)
		os.Exit(1)
	}
	if !errors.Is(err, context.DeadlineExceeded) && !isClientTimeout(err) {
		fmt.Fprintf(os.Stderr, "FAIL: expected context.DeadlineExceeded, got %T %v\n", err, err)
		os.Exit(1)
	}
	time.Sleep(500 * time.Millisecond)
	settled := runtime.NumGoroutine()
	fmt.Fprintf(os.Stderr, "pre=%d settled=%d took=%s err=%v\n", pre, settled, took, err)
	if took > 2*time.Second {
		fmt.Fprintf(os.Stderr, "FAIL: cancellation took %s, expected < 2s\n", took)
		os.Exit(1)
	}
	if settled > pre+8 {
		fmt.Fprintf(os.Stderr, "FAIL: goroutine leak: pre=%d settled=%d\n", pre, settled)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK: probe_context_body\n")
}

func isClientTimeout(err error) bool {
	var te interface{ Timeout() bool }
	if errors.As(err, &te) {
		return te.Timeout()
	}
	return false
}
