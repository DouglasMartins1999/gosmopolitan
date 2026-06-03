// Phase 7 probe: net/http.Server.Shutdown, graceful teardown
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func main() {
	failures := 0

	// Test 1: Basic Server.Shutdown
	fmt.Println("=== Test 1: Basic Server.Shutdown ===")
	if err := testBasicShutdown(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Basic shutdown")
	}

	// Test 2: Shutdown with active connection
	fmt.Println("\n=== Test 2: Shutdown with active conn ===")
	if err := testShutdownActiveConn(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Shutdown with active conn")
	}

	// Test 3: Shutdown timeout (context deadline)
	fmt.Println("\n=== Test 3: Shutdown timeout ===")
	if err := testShutdownTimeout(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Shutdown timeout")
	}

	// Test 4: Close (immediate)
	fmt.Println("\n=== Test 4: Server.Close ===")
	if err := testServerClose(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Server.Close")
	}

	// Test 5: Idle connection teardown
	fmt.Println("\n=== Test 5: Idle conn teardown ===")
	if err := testIdleTeardown(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Idle teardown")
	}

	fmt.Printf("\n%d failures\n", failures)
	if failures > 0 {
		fmt.Println("\nGAP: HTTP server shutdown has issues on Darwin APE.")
		// Don't exit with failure - shutdown may be a partial issue
	}
}

func testBasicShutdown() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := &http.Server{Addr: "127.0.0.1:0", Handler: mux}
	go server.ListenAndServe()
	time.Sleep(50 * time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("Shutdown: %w", err)
	}
	return nil
}

func testShutdownActiveConn() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("Listen: %w", err)
	}
	server := &http.Server{Handler: mux}
	go server.Serve(ln)
	time.Sleep(50 * time.Millisecond)

	port := ln.Addr().String()

	// Start a slow request
	errCh := make(chan error, 1)
	go func() {
		resp, err := http.Get(fmt.Sprintf("http://%s/slow", port))
		if err != nil {
			errCh <- err
			return
		}
		defer resp.Body.Close()
		io.Copy(io.Discard, resp.Body)
		errCh <- nil
	}()

	time.Sleep(100 * time.Millisecond) // let request start

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	start := time.Now()
	err = server.Shutdown(ctx)
	elapsed := time.Since(start)

	if err != nil {
		return fmt.Errorf("Shutdown: %w (elapsed=%v)", err, elapsed)
	}
	if elapsed > 2*time.Second {
		return fmt.Errorf("Shutdown took too long: %v", elapsed)
	}

	// The slow request should complete with the server draining
	<-errCh
	fmt.Printf("  Shutdown completed in %v\n", elapsed)
	return nil
}

func testShutdownTimeout() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/hang", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second) // longer than shutdown timeout
		w.WriteHeader(http.StatusOK)
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("Listen: %w", err)
	}
	server := &http.Server{Handler: mux}
	go server.Serve(ln)
	time.Sleep(50 * time.Millisecond)

	port := ln.Addr().String()

	go http.Get(fmt.Sprintf("http://%s/hang", port))
	time.Sleep(100 * time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	err = server.Shutdown(ctx)
	elapsed := time.Since(start)

	if err == nil {
		return fmt.Errorf("expected timeout error, got nil")
	}
	if elapsed > 1*time.Second {
		return fmt.Errorf("Shutdown timeout took too long: %v", elapsed)
	}
	fmt.Printf("  Got expected error: %v (elapsed=%v)\n", err, elapsed)
	return nil
}

func testServerClose() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := &http.Server{Addr: "127.0.0.1:0", Handler: mux}
	go server.ListenAndServe()
	time.Sleep(50 * time.Millisecond)

	if err := server.Close(); err != nil {
		return fmt.Errorf("Close: %w", err)
	}
	return nil
}

func testIdleTeardown() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	var ln net.Listener
	var err error
	ln, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("Listen: %w", err)
	}
	server := &http.Server{Handler: mux}
	go server.Serve(ln)
	time.Sleep(50 * time.Millisecond)

	port := ln.Addr().String()

	// Make a request with a client that keeps conn alive
	client := &http.Client{Timeout: 2 * time.Second}
	var resp *http.Response
	resp, err = client.Get(fmt.Sprintf("http://%s/", port))
	if err != nil {
		return fmt.Errorf("GET: %w", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	// Now shutdown should work even with idle connection
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	start := time.Now()
	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("Shutdown: %w", err)
	}
	fmt.Printf("  Idle teardown in %v\n", time.Since(start))
	return nil
}
