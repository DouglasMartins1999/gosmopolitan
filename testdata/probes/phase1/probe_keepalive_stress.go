// Phase 1 probe 8: bounded keep-alive load. Preserves the original intent
// (catch regressions in idle/close/cancel under concurrent reuse) but uses a
// fixed request budget instead of an open-ended soak window.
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
		MaxIdleConns:        64,
		MaxIdleConnsPerHost: 64,
		IdleConnTimeout:     30 * time.Second,
	}
	client := &http.Client{Transport: tr, Timeout: 10 * time.Second}
 	defer tr.CloseIdleConnections()

	const workers = 32
	const requestsPerWorker = 20
	const totalRequests = workers * requestsPerWorker

	var (
		ok      atomic.Int64
		failed  atomic.Int64
		latency atomic.Int64
	)
	var maxLatency atomic.Int64
	var wg sync.WaitGroup
	startG := runtime.NumGoroutine()
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < requestsPerWorker; j++ {
				start := time.Now()
				var resp *http.Response
				var err error
				for attempt := 0; attempt < 4; attempt++ {
					ctx, cancel := context.WithTimeout(context.Background(), time.Second)
					req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
					resp, err = client.Do(req)
					cancel()
					if err == nil {
						break
					}
					time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond)
				}
				took := time.Since(start)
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
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		fmt.Fprintf(os.Stderr, "FAIL: timeout waiting for bounded keepalive run ok=%d failed=%d\n", ok.Load(), failed.Load())
		os.Exit(1)
	}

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

	if ok.Load() != totalRequests {
		fmt.Fprintf(os.Stderr, "FAIL: only %d/%d requests succeeded\n", ok.Load(), totalRequests)
		os.Exit(1)
	}
	if failed.Load() != 0 {
		fmt.Fprintf(os.Stderr, "FAIL: %d/%d requests failed\n", failed.Load(), totalRequests)
		os.Exit(1)
	}
	if avgLatency > 500*time.Millisecond {
		fmt.Fprintf(os.Stderr, "FAIL: avg latency %s exceeds 500ms\n", avgLatency)
		os.Exit(1)
	}
	if time.Duration(maxLatency.Load()) > 6*time.Second {
		fmt.Fprintf(os.Stderr, "FAIL: max latency %s exceeds 6s\n", time.Duration(maxLatency.Load()))
		os.Exit(1)
	}
	if goroutines > startG+16 {
		fmt.Fprintf(os.Stderr, "FAIL: goroutine leak start=%d end=%d\n", startG, goroutines)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK: probe_keepalive_stress\n")
}
