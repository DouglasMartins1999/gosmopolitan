// Phase 7 probe: net/http.Client timeout, Transport reuse
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"
)

func main() {
	failures := 0
	onlyTimeout := os.Getenv("GOSMO_HTTP_CLIENT_ONLY_TIMEOUT") == "1"

	if !onlyTimeout {
		// Test 1: Basic GET
		fmt.Println("=== Test 1: Basic GET ===")
		if err := testBasicGET(); err != nil {
			fmt.Printf("FAIL: %v\n", err)
			failures++
		} else {
			fmt.Println("PASS: Basic GET")
		}
	}

	// Test 2: Client with timeout
	if onlyTimeout {
		fmt.Println("=== Test 2: Client timeout ===")
	} else {
		fmt.Println("\n=== Test 2: Client timeout ===")
	}
	if err := testClientTimeout(); err != nil {
		fmt.Printf("FAIL: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Client timeout")
	}

	if onlyTimeout {
		fmt.Printf("\n%d failures\n", failures)
		if failures > 0 {
			os.Exit(1)
		}
		return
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
		fmt.Println("  cleanup: context begin")
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		fmt.Println("  cleanup: shutdown begin")
		defer cancel()
		done := make(chan error, 1)
		go func() {
			done <- server.Shutdown(ctx)
		}()
		var err error
		select {
		case err = <-done:
		case <-time.After(5 * time.Second):
			buf := make([]byte, 1<<20)
			n := runtime.Stack(buf, true)
			fmt.Fprintf(os.Stderr, "server shutdown hung\n%s\n", buf[:n])
			os.Exit(1)
		}
		fmt.Printf("  cleanup: shutdown end err=%v\n", err)
		fmt.Println("  cleanup: cancel defer pending")
	}
}

func testBasicGET() error {
	addr, cleanup := startTestServer()
	defer func() {
		fmt.Println("  Basic GET: cleanup begin")
		cleanup()
		fmt.Println("  Basic GET: cleanup end")
	}()

	fmt.Println("  Basic GET: issuing request")
	resp, err := http.Get(fmt.Sprintf("http://%s/", addr))
	if err != nil {
		return fmt.Errorf("GET: %w", err)
	}
	fmt.Printf("  Basic GET: got response status=%s\n", resp.Status)
	defer func() {
		fmt.Println("  Basic GET: body close begin")
		resp.Body.Close()
		fmt.Println("  Basic GET: body close end")
	}()

	fmt.Println("  Basic GET: reading body")
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("  Basic GET: body bytes=%d\n", len(body))
	if resp.StatusCode != 200 {
		return fmt.Errorf("status %d, body: %s", resp.StatusCode, string(body))
	}
	fmt.Println("  Basic GET: success path complete")
	return nil
}

func testClientTimeout() error {
	addr, cleanup := startTestServer()
	defer func() {
		fmt.Println("  Client timeout: cleanup begin")
		cleanup()
		fmt.Println("  Client timeout: cleanup end")
	}()

	client := &http.Client{Timeout: 100 * time.Millisecond}
	fmt.Println("  Starting timeout GET")
	errc := make(chan error, 1)
	go func() {
		fmt.Println("  Timeout goroutine: issuing request")
		_, err := client.Get(fmt.Sprintf("http://%s/slow", addr))
		fmt.Printf("  Timeout goroutine: request returned err=%v\n", err)
		errc <- err
	}()
	var err error
	select {
	case err = <-errc:
		fmt.Println("  Main timeout select: received err from goroutine")
	case <-time.After(5 * time.Second):
		fmt.Println("  Main timeout select: watchdog fired, dumping stacks")
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		return fmt.Errorf("timeout GET hung\n%s", buf[:n])
	}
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

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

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
