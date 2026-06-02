// Phase 1 probe 4: http.Server.Shutdown with a context that is already
// expired. The server has an in-flight slow request. We expect Shutdown to
// return quickly with the context error and the server to no longer accept
// new connections.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"runtime"
	"time"
)

func main() {
	stall := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		<-stall
		_, _ = io.WriteString(w, "ok")
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: listen: %v\n", err)
		os.Exit(1)
	}
	srv := &http.Server{Handler: mux}
	go func() {
		_ = srv.Serve(ln)
	}()

	addr := ln.Addr().String()
	// Start a slow request that will be in-flight when Shutdown is called.
	started := make(chan struct{})
	go func() {
		close(started)
		_, _ = http.Get("http://" + addr + "/")
	}()
	<-started
	time.Sleep(100 * time.Millisecond)

	pre := runtime.NumGoroutine()
	expiredCtx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	start := time.Now()
	shutdownErr := srv.Shutdown(expiredCtx)
	took := time.Since(start)
	close(stall)

	if shutdownErr == nil {
		fmt.Fprintf(os.Stderr, "FAIL: Shutdown with expired ctx returned nil in %s\n", took)
		os.Exit(1)
	}
	if !errors.Is(shutdownErr, context.DeadlineExceeded) {
		fmt.Fprintf(os.Stderr, "FAIL: Shutdown err = %v, want context.DeadlineExceeded\n", shutdownErr)
		os.Exit(1)
	}
	_ = srv.Close()
	time.Sleep(500 * time.Millisecond)
	settled := runtime.NumGoroutine()
	fmt.Fprintf(os.Stderr, "pre=%d settled=%d shutdown=%s err=%v\n", pre, settled, took, shutdownErr)
	if took > 2*time.Second {
		fmt.Fprintf(os.Stderr, "FAIL: Shutdown took %s, expected < 2s\n", took)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "OK: probe_shutdown_expired\n")
}
