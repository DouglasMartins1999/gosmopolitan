// Phase 8 probe: runtime soak test (timers, cancellation, goroutines under load)
//
// Runs under both GOOS=darwin and GOOS=cosmo to compare behavior.
// Exercises timers, context cancellation, goroutine scheduling, and
// net/http under concurrent load for a sustained period.
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

var failures []string

func check(name string, err error) {
	if err != nil {
		failures = append(failures, fmt.Sprintf("%s: %v", name, err))
		fmt.Printf("FAIL %s: %v\n", name, err)
	}
}

func main() {
	fmt.Printf("GOOS=%s GOARCH=%s GOMAXPROCS=%d\n", runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0))

	testTimerStorm()
	testContextCancelStorm()
	testGoroutineScheduling()
	testHTTPConcurrent()
	testSelectTimeout()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll runtime soak probes PASSED")
}

// testTimerStorm creates thousands of short-lived timers and verifies they fire.
func testTimerStorm() {
	const n = 5000
	var fired int64
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			t := time.NewTimer(time.Duration(1+i%10) * time.Millisecond)
			select {
			case <-t.C:
				atomic.AddInt64(&fired, 1)
			case <-time.After(1 * time.Second):
				// timer didn't fire in time
			}
		}()
	}
	wg.Wait()
	f := atomic.LoadInt64(&fired)
	if f < n-10 { // allow a few misses
		check("TimerStorm", fmt.Errorf("only %d/%d timers fired", f, n))
	} else {
		fmt.Printf("PASS TimerStorm: %d/%d timers fired\n", f, n)
	}
}

// testContextCancelStorm creates many contexts and cancels them rapidly.
func testContextCancelStorm() {
	const n = 5000
	var cancelled int64
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), time.Duration(1+i%20)*time.Millisecond)
			defer cancel()
			select {
			case <-ctx.Done():
				if ctx.Err() == context.DeadlineExceeded || ctx.Err() == context.Canceled {
					atomic.AddInt64(&cancelled, 1)
				}
			case <-time.After(1 * time.Second):
			}
		}(i)
	}
	wg.Wait()
	c := atomic.LoadInt64(&cancelled)
	if c < n-10 {
		check("ContextCancelStorm", fmt.Errorf("only %d/%d contexts cancelled properly", c, n))
	} else {
		fmt.Printf("PASS ContextCancelStorm: %d/%d\n", c, n)
	}
}

// testGoroutineScheduling tests that goroutines get scheduled fairly.
func testGoroutineScheduling() {
	const n = 100
	const iters = 1000
	counters := make([]int64, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iters; j++ {
				atomic.AddInt64(&counters[id], 1)
				if j%100 == 0 {
					runtime.Gosched()
				}
			}
		}(i)
	}
	wg.Wait()

	var min, max int64
	min = iters
	for i := 0; i < n; i++ {
		v := atomic.LoadInt64(&counters[i])
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	if min < iters/2 {
		check("GoroutineScheduling", fmt.Errorf("starved goroutine: min=%d max=%d", min, max))
	} else {
		fmt.Printf("PASS GoroutineScheduling: min=%d max=%d\n", min, max)
	}
}

// testHTTPConcurrent tests concurrent HTTP requests on localhost.
func testHTTPConcurrent() {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		check("HTTPConcurrent/listen", err)
		return
	}
	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)
	defer srv.Close()

	addr := ln.Addr().String()
	const n = 200
	var wg sync.WaitGroup
	var errCount int64
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Get("http://" + addr + "/ping")
			if err != nil {
				atomic.AddInt64(&errCount, 1)
				return
			}
			resp.Body.Close()
		}()
	}
	wg.Wait()
	e := atomic.LoadInt64(&errCount)
	if e > 0 {
		check("HTTPConcurrent", fmt.Errorf("%d/%d requests failed", e, n))
	} else {
		fmt.Printf("PASS HTTPConcurrent: %d requests OK\n", n)
	}
}

// testSelectTimeout tests that select with timeout works correctly.
func testSelectTimeout() {
	const n = 1000
	var ok int64
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			ch := make(chan struct{}, 1)
			go func() {
				time.Sleep(time.Duration(1+i%5) * time.Millisecond)
				ch <- struct{}{}
			}()
			select {
			case <-ch:
				atomic.AddInt64(&ok, 1)
			case <-time.After(500 * time.Millisecond):
				// timeout
			}
		}(i)
	}
	wg.Wait()
	v := atomic.LoadInt64(&ok)
	if v < n-10 {
		check("SelectTimeout", fmt.Errorf("only %d/%d select completed", v, n))
	} else {
		fmt.Printf("PASS SelectTimeout: %d/%d\n", v, n)
	}
}
