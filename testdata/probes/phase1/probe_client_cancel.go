// Phase 1 probe 7: http.Client.Do canceled during Body send. Uses a slow
// handler that blocks on reading the request body, while the client
// cancels via a context right after starting the request.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"time"
)

type slowReader struct {
	remaining int
}

func (s *slowReader) Read(p []byte) (int, error) {
	if s.remaining <= 0 {
		return 0, io.EOF
	}
	if len(p) > s.remaining {
		p = p[:s.remaining]
	}
	for i := range p {
		p[i] = 'x'
	}
	s.remaining -= len(p)
	time.Sleep(20 * time.Millisecond)
	return len(p), nil
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	pre := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	body := &slowReader{remaining: 1 << 20}
	req, err := http.NewRequestWithContext(ctx, "POST", srv.URL, io.NopCloser(body))
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: NewRequest: %v\n", err)
		os.Exit(1)
	}

	start := time.Now()
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	_, err = http.DefaultClient.Do(req)
	took := time.Since(start)

	if err == nil {
		fmt.Fprintf(os.Stderr, "FAIL: expected cancellation error, got nil in %s\n", took)
		os.Exit(1)
	}
	if took > 3*time.Second {
		fmt.Fprintf(os.Stderr, "FAIL: cancel took %s, expected < 3s\n", took)
		os.Exit(1)
	}

	time.Sleep(500 * time.Millisecond)
	settled := runtime.NumGoroutine()
	fmt.Fprintf(os.Stderr, "pre=%d settled=%d took=%s err=%v\n", pre, settled, took, err)
	if settled > pre+8 {
		fmt.Fprintf(os.Stderr, "FAIL: goroutine leak: pre=%d settled=%d\n", pre, settled)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK: probe_client_cancel\n")
}
