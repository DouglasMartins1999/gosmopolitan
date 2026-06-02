// Minimal probe: simple HTTP request to httptest.NewServer. No custom
// transport, no keepalive, no shutdown. Just verify a request can be made.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok")
	}))
	defer srv.Close()

	client := &http.Client{Timeout: 5 * time.Second}
	start := time.Now()
	resp, err := client.Get(srv.URL)
	took := time.Since(start)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: %v took=%s\n", err, took)
		os.Exit(1)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Fprintf(os.Stderr, "status=%d body=%q took=%s\n", resp.StatusCode, body, took)
}
