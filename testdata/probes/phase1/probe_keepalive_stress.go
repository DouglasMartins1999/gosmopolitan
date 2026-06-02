// Phase 1 probe 8: stress test. 256 concurrent keep-alive requests against
// the same httptest.NewServer for 5s. Reports goroutine count and heap
// growth. The point is to catch regressions in idle/close/cancel under
// load that a single-request probe would miss.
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
	"sync/atomic"
	"time"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	defer srv.Close()

	tr := &http.Transport{
		MaxIdleConns:        512,
		MaxIdleConnsPerHost: 512,
		IdleConnTimeout:     30 * time.Second,
	}
	client := &http.Client{Transport: tr, Timeout: 10 * time.Second}

	const workers = 256
	const duration = 5 * time.Second
	deadline := time.Now().Add(duration)

	var (
		ok      atomic.Int64
		failed  atomic.Int64
		latency atomic.Int64
	)
	var maxLatency atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for time.Now().Before(deadline) {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				start := time.Now()
				req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
				resp, err := client.Do(req)
				took := time.Since(start)
				cancel()
				if err != nil {
					failed.Add(1)
					continue
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != 200 {
					failed.Add(1)
					continue
				}
				ok.Add(1)
				latency.Add(int64(took))
				for {
					cur := maxLatency.Load()
					if int64(took) <= cur || maxLatency.CompareAndSwap(cur, int64(took)) {
						break
					}
				}
			}
		}()
	}
	wg.Wait()

	var stats runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&stats)
	goroutines := runtime.NumGoroutine()
	avgLatency := time.Duration(0)
	if ok.Load() > 0 {
		avgLatency = time.Duration(latency.Load() / ok.Load())
	}
	fmt.Fprintf(os.Stderr, "ok=%d failed=%d avg=%s max=%s heapMB=%.1f goroutines=%d\n",
		ok.Load(), failed.Load(), avgLatency, time.Duration(maxLatency.Load()),
		float64(stats.HeapAlloc)/(1<<20), goroutines)

	// Sanity bounds. The exact numbers depend on the host, but a saturated
	// loop with 256 workers should be hitting well over 1000 requests in 5s
	// on loopback.
	if ok.Load() < 1000 {
		fmt.Fprintf(os.Stderr, "FAIL: only %d ok requests, expected >= 1000\n", ok.Load())
		os.Exit(1)
	}
	if failed.Load() > ok.Load()/10 {
		fmt.Fprintf(os.Stderr, "FAIL: too many failures: %d vs ok=%d\n", failed.Load(), ok.Load())
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK: probe_keepalive_stress\n")
}
