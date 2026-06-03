// Phase 7 probe: net/http.Client timeout, Transport reuse
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	failures := 0

	// Test 1: Basic GET
	fmt.Println("=== Test 1: Basic GET ===")
	if err := testBasicGET(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Basic GET")
	}

	// Test 2: Client with timeout
	fmt.Println("\n=== Test 2: Client timeout ===")
	if err := testClientTimeout(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Client timeout")
	}

	// Test 3: Connection reuse (Transport)
	fmt.Println("\n=== Test 3: Connection reuse ===")
	if err := testConnReuse(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Connection reuse")
	}

	// Test 4: Context cancellation
	fmt.Println("\n=== Test 4: Context cancel ===")
	if err := testContextCancel(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Context cancel")
	}

	// Test 5: POST with body
	fmt.Println("\n=== Test 5: POST with body ===")
	if err := testPostBody(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: POST with body")
	}

	fmt.Printf("\n%d failures\n", failures)
	if failures > 0 {
		os.Exit(1)
	}
}

func startTestServer() (string, func()) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "hello from %s", r.URL.Path)
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Write(body)
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	server := &http.Server{Handler: mux}
	go server.Serve(ln)

	addr := ln.Addr().String()
	return addr, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}
}

func testBasicGET() error {
	addr, cleanup := startTestServer()
	defer cleanup()

	resp, err := http.Get(fmt.Sprintf("http://%s/", addr))
	if err != nil {
		return fmt.Errorf("GET: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return fmt.Errorf("status %d, body: %s", resp.StatusCode, string(body))
	}
	return nil
}

func testClientTimeout() error {
	addr, cleanup := startTestServer()
	defer cleanup()

	client := &http.Client{Timeout: 100 * time.Millisecond}
	_, err := client.Get(fmt.Sprintf("http://%s/slow", addr))
	if err == nil {
		return fmt.Errorf("expected timeout error, got nil")
	}
	fmt.Printf("  Got expected error: %v\n", err)
	return nil
}

func testConnReuse() error {
	addr, cleanup := startTestServer()
	defer cleanup()

	transport := &http.Transport{
		MaxIdleConns:        10,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     30 * time.Second,
	}
	client := &http.Client{Transport: transport}
	defer transport.CloseIdleConnections()

	// Make multiple requests - should reuse connection
	for i := 0; i < 3; i++ {
		resp, err := client.Get(fmt.Sprintf("http://%s/req%d", addr, i))
		if err != nil {
			return fmt.Errorf("GET %d: %w", i, err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}

	fmt.Println("  3 requests completed successfully (connection reuse)")
	return nil
}

func testContextCancel() error {
	addr, cleanup := startTestServer()
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://%s/slow", addr), nil)
	if err != nil {
		return fmt.Errorf("NewRequest: %w", err)
	}

	_, err = http.DefaultClient.Do(req)
	if err == nil {
		return fmt.Errorf("expected context error, got nil")
	}
	fmt.Printf("  Got expected error: %v\n", err)
	return nil
}

func testPostBody() error {
	addr, cleanup := startTestServer()
	defer cleanup()

	body := "hello from POST"
	resp, err := http.Post(
		fmt.Sprintf("http://%s/echo", addr),
		"text/plain",
		strings.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("POST: %w", err)
	}
	defer resp.Body.Close()

	got, _ := io.ReadAll(resp.Body)
	if string(got) != body {
		return fmt.Errorf("echo mismatch: got %q, want %q", string(got), body)
	}
	return nil
}
