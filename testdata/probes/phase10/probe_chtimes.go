package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	dir, err := os.MkdirTemp("", "probe-chtimes-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "file")
	if err := os.WriteFile(path, []byte("timestamps"), 0644); err != nil {
		panic(err)
	}
	want := time.Unix(1_700_000_000, 123_456_000)
	for _, name := range []string{path, dir} {
		if err := os.Chtimes(name, want, want); err != nil {
			panic(fmt.Sprintf("chtimes %s: %v", filepath.Base(name), err))
		}
		info, err := os.Stat(name)
		if err != nil {
			panic(err)
		}
		if delta := info.ModTime().Sub(want); delta < -time.Millisecond || delta > time.Millisecond {
			panic(fmt.Sprintf("modtime %s = %s, want %s", filepath.Base(name), info.ModTime(), want))
		}
	}
	fmt.Println("PASS file and directory timestamps")
}
