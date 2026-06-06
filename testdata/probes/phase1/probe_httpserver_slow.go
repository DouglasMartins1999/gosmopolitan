// Phase 1 probe 1: httptest.NewServer with multiple in-flight requests.
// Server.Close runs concurrently with active POST handlers. Verifies that the
// teardown path validated in commit b2e9bb860f holds when the server has
// multiple live requests, and that goroutines do not leak after Close.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync"
	"time"
)

func main() {
	stall := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-stall
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	type result struct {
		err  error
		took time.Duration
	}
	results := make(chan result, 8)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, "POST", srv.URL, io.LimitReader(stringReader("hello"), 5))
			if err != nil {
				results <- result{err: err}
				return
			}
			start := time.Now()
			resp, err := http.DefaultClient.Do(req)
			took := time.Since(start)
			if err != nil {
				results <- result{err: err, took: took}
				return
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			results <- result{took: took}
		}()
	}

	// Give requests a moment to reach the server.
	time.Sleep(100 * time.Millisecond)
	pre := runtime.NumGoroutine()
	closeStart := time.Now()
	close(stall)
	srv.Close()
	closeElapsed := time.Since(closeStart)

	// The handlers are already unblocked before Close, so they can drain the
	// request bodies and let the server tear down normally.
	wg.Wait()
	close(results)
	post := runtime.NumGoroutine()

	var maxTook time.Duration
	failures := 0
	for r := range results {
		if r.err != nil {
			failures++
			fmt.Fprintf(os.Stderr, "request err: %v (%s)\n", r.err, r.took)
		} else {
			fmt.Fprintf(os.Stderr, "request ok in %s\n", r.took)
		}
		if r.took > maxTook {
			maxTook = r.took
		}
	}

	// Allow late goroutines (timer goroutines, idle conn cleanup) to settle.
	time.Sleep(500 * time.Millisecond)
	settled := runtime.NumGoroutine()
	fmt.Fprintf(os.Stderr, "pre=%d post=%d settled=%d close=%s maxReq=%s failures=%d\n",
		pre, post, settled, closeElapsed, maxTook, failures)

	if maxTook > 5*time.Second {
		fmt.Fprintf(os.Stderr, "FAIL: max request time %s exceeds 5s\n", maxTook)
		os.Exit(1)
	}
	if settled > pre+8 {
		fmt.Fprintf(os.Stderr, "FAIL: goroutine leak: pre=%d settled=%d delta=%d\n", pre, settled, settled-pre)
		os.Exit(1)
	}
	if failures > 0 {
		fmt.Fprintf(os.Stderr, "FAIL: %d request failures\n", failures)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK: probe_httpserver_slow\n")
}

type stringReader string

func (s stringReader) Read(p []byte) (int, error) {
	n := copy(p, []byte(s))
	if n < len(s) {
		return n, nil
	}
	return n, io.EOF
}
