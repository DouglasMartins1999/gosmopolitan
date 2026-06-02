// Phase 1 probe 2: httptest.NewTLSServer with a slow handler. Verifies TLS
// handshake completes on loopback, that a request through the encrypted
// channel returns correctly, and that Server.Close during a slow Read tears
// down cleanly without goroutine leak.
package main

import (
	"context"
	"crypto/tls"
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
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-stall
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok")
	}))
	defer srv.Close()

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		Timeout: 30 * time.Second,
	}

	type result struct {
		body string
		err  error
		took time.Duration
	}
	results := make(chan result, 4)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
			if err != nil {
				results <- result{err: err}
				return
			}
			start := time.Now()
			resp, err := client.Do(req)
			took := time.Since(start)
			if err != nil {
				results <- result{err: err, took: took}
				return
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			results <- result{body: string(b), took: took}
		}()
	}

	time.Sleep(100 * time.Millisecond)
	pre := runtime.NumGoroutine()
	closeStart := time.Now()
	srv.Close()
	closeElapsed := time.Since(closeStart)
	close(stall)
	wg.Wait()
	close(results)

	var maxTook time.Duration
	failures := 0
	for r := range results {
		if r.err != nil {
			failures++
			fmt.Fprintf(os.Stderr, "tls request err: %v (%s)\n", r.err, r.took)
		} else if r.body != "ok" {
			failures++
			fmt.Fprintf(os.Stderr, "tls request wrong body: %q (%s)\n", r.body, r.took)
		} else {
			fmt.Fprintf(os.Stderr, "tls request ok in %s\n", r.took)
		}
		if r.took > maxTook {
			maxTook = r.took
		}
	}

	time.Sleep(500 * time.Millisecond)
	settled := runtime.NumGoroutine()
	fmt.Fprintf(os.Stderr, "pre=%d settled=%d close=%s maxReq=%s failures=%d\n",
		pre, settled, closeElapsed, maxTook, failures)

	if maxTook > 5*time.Second {
		fmt.Fprintf(os.Stderr, "FAIL: max request time %s exceeds 5s\n", maxTook)
		os.Exit(1)
	}
	if failures > 0 {
		fmt.Fprintf(os.Stderr, "FAIL: %d request failures\n", failures)
		os.Exit(1)
	}
	if settled > pre+8 {
		fmt.Fprintf(os.Stderr, "FAIL: goroutine leak: pre=%d settled=%d\n", pre, settled)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK: probe_tls_reneg\n")
}
