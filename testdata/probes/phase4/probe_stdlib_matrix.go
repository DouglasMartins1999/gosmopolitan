// Phase 4 probe: stdlib matrix. Exits 0 on full pass, 1 on any failure.
// Covers encoding/{json,gob,binary}, compress/gzip, archive/{tar,zip},
// runtime/trace, runtime/metrics.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime/metrics"
	"runtime/trace"
	"sync"
	"time"
)

var failures []string

func check(name string, err error) {
	if err != nil {
		failures = append(failures, fmt.Sprintf("%s: %v", name, err))
		fmt.Println("FAIL", name, err)
		return
	}
	fmt.Println("OK   ", name)
}

func testJSON() {
	type S struct {
		N int    `json:"n"`
		S string `json:"s"`
		B bool   `json:"b"`
	}
	in := S{N: 42, S: "olá", B: true}
	b, err := json.Marshal(in)
	check("json.Marshal", err)
	var out S
	err = json.Unmarshal(b, &out)
	check("json.Unmarshal", err)
	if in != out {
		failures = append(failures, "json: round-trip mismatch")
	}
}

func testGob() {
	type S struct {
		N int
		S string
	}
	in := S{N: 7, S: "mundo"}
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	check("gob.Encode", enc.Encode(in))
	dec := gob.NewDecoder(&buf)
	var out S
	check("gob.Decode", dec.Decode(&out))
	if in != out {
		failures = append(failures, "gob: round-trip mismatch")
	}
}

func testBinary() {
	in := uint64(0xDEADBEEFCAFEBABE)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], in)
	out := binary.BigEndian.Uint64(buf[:])
	if in != out {
		failures = append(failures, "binary: round-trip mismatch")
	}
	check("binary.Uint64/PutUint64", nil)
}

func testGzip() {
	in := []byte("Hello, world! Hello, world! Hello, world! Hello, world!")
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	_, err := gw.Write(in)
	check("gzip.Write", err)
	check("gzip.Close", gw.Close())
	gr, err := gzip.NewReader(&buf)
	check("gzip.NewReader", err)
	defer gr.Close()
	out, err := io.ReadAll(gr)
	check("gzip.Read", err)
	if !bytes.Equal(in, out) {
		failures = append(failures, "gzip: round-trip mismatch")
	}
}

func testTar() {
	in := []byte("conteudo do arquivo tar de teste")
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	hdr := &tar.Header{Name: "ola.txt", Mode: 0644, Size: int64(len(in))}
	check("tar.WriteHeader", tw.WriteHeader(hdr))
	_, err := tw.Write(in)
	check("tar.Write", err)
	check("tar.Close", tw.Close())
	tr := tar.NewReader(&buf)
	h, err := tr.Next()
	check("tar.Next", err)
	if h == nil || h.Name != "ola.txt" {
		failures = append(failures, "tar: header mismatch")
		return
	}
	out, err := io.ReadAll(tr)
	check("tar.Read", err)
	if !bytes.Equal(in, out) {
		failures = append(failures, "tar: body mismatch")
	}
}

func testZip() {
	in := []byte("conteudo do arquivo zip de teste")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("ola.txt")
	check("zip.Create", err)
	_, err = w.Write(in)
	check("zip.Write", err)
	check("zip.Close", zw.Close())
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	check("zip.NewReader", err)
	rc, err := zr.Open("ola.txt")
	check("zip.Open", err)
	defer rc.Close()
	out, err := io.ReadAll(rc)
	check("zip.Read", err)
	if !bytes.Equal(in, out) {
		failures = append(failures, "zip: body mismatch")
	}
}

func testTrace() {
	tmp, err := os.CreateTemp("", "probe_trace_*.out")
	check("trace.CreateTemp", err)
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	err = trace.Start(tmp)
	check("trace.Start", err)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, task := trace.NewTask(context.Background(), "test")
			defer task.End()
			time.Sleep(5 * time.Millisecond)
		}()
	}
	wg.Wait()
	trace.Stop()
	fmt.Println("OK    trace.Start/Stop (Stop returns no value)")
}

func testMetrics() {
	samples := []metrics.Sample{
		{Name: "/gc/heap/objects:objects"},
		{Name: "/memory/classes/heap/stacks:bytes"},
		{Name: "/sched/goroutines:goroutines"},
	}
	metrics.Read(samples)
	for _, s := range samples {
		switch s.Value.Kind() {
		case metrics.KindUint64:
			v := s.Value.Uint64()
			fmt.Printf("     metric %s = %d\n", s.Name, v)
		case metrics.KindFloat64:
			v := s.Value.Float64()
			fmt.Printf("     metric %s = %f\n", s.Name, v)
		default:
			failures = append(failures, fmt.Sprintf("metrics: unexpected kind for %s", s.Name))
		}
	}
	check("metrics.Read", nil)
}

func main() {
	testJSON()
	testGob()
	testBinary()
	testGzip()
	testTar()
	testZip()
	testTrace()
	testMetrics()
	if len(failures) > 0 {
		fmt.Println("\nFAIL summary:")
		for _, f := range failures {
			fmt.Println(" -", f)
		}
		os.Exit(1)
	}
	fmt.Println("\nAll stdlib matrix probes PASSED")
}
