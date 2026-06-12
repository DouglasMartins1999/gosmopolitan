// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"archive/zip"
	"bytes"
	"cmd/internal/cosmoape"
	"cmd/internal/sys"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCombineAcceptsAPEAndRawELFInputs(t *testing.T) {
	dir := t.TempDir()
	amd64ELF := minimalELF(t, 0x3e)
	arm64ELF := minimalELF(t, 0xb7)
	asset := testZipAsset(t, "asset.txt", "preserved")
	amd64APE, err := cosmoape.Build(cosmoape.BuildConfig{
		Inputs: []cosmoape.Input{{ELF: amd64ELF, Arch: sys.AMD64}},
		Assets: []cosmoape.ZipAsset{asset},
	})
	if err != nil {
		t.Fatal(err)
	}
	amd64Path := filepath.Join(dir, "hello_amd64.com")
	arm64Path := filepath.Join(dir, "hello_arm64.elf")
	outPath := filepath.Join(dir, "hello_fat.com")
	if err := os.WriteFile(amd64Path, amd64APE, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arm64Path, arm64ELF, 0755); err != nil {
		t.Fatal(err)
	}

	runBuild([]string{"-o", outPath, amd64Path, arm64Path})

	out, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	inputs, err := cosmoape.InputsFromAPE(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) != 2 {
		t.Fatalf("combined payloads = %d, want 2", len(inputs))
	}
	if inputs[0].Arch != sys.AMD64 || inputs[1].Arch != sys.ARM64 {
		t.Fatalf("combined arches = %v, %v; want amd64, arm64", inputs[0].Arch, inputs[1].Arch)
	}
	if got := readZipFiles(t, out)["asset.txt"]; got != "preserved" {
		t.Fatalf("combined zip asset = %q, want preserved", got)
	}
}

func minimalELF(t *testing.T, machine uint16) []byte {
	t.Helper()
	const phoff = 64
	elf := make([]byte, 4096)
	copy(elf[0:4], "\x7fELF")
	elf[4] = 2
	elf[5] = 1
	elf[6] = 1
	binary.LittleEndian.PutUint16(elf[16:], 2)
	binary.LittleEndian.PutUint16(elf[18:], machine)
	binary.LittleEndian.PutUint32(elf[20:], 1)
	binary.LittleEndian.PutUint64(elf[24:], 0x400000)
	binary.LittleEndian.PutUint64(elf[32:], phoff)
	binary.LittleEndian.PutUint16(elf[52:], 64)
	binary.LittleEndian.PutUint16(elf[54:], 56)
	binary.LittleEndian.PutUint16(elf[56:], 1)

	binary.LittleEndian.PutUint32(elf[phoff:], 1)   // PT_LOAD
	binary.LittleEndian.PutUint32(elf[phoff+4:], 5) // PF_R|PF_X
	binary.LittleEndian.PutUint64(elf[phoff+8:], 0)
	binary.LittleEndian.PutUint64(elf[phoff+16:], 0x400000)
	binary.LittleEndian.PutUint64(elf[phoff+24:], 0x400000)
	binary.LittleEndian.PutUint64(elf[phoff+32:], uint64(len(elf)))
	binary.LittleEndian.PutUint64(elf[phoff+40:], uint64(len(elf)))
	binary.LittleEndian.PutUint64(elf[phoff+48:], 4096)
	copy(elf[256:], []byte("cosmoape test payload"))
	if bytes.Count(elf, []byte("\x7fELF")) != 1 {
		t.Fatalf("test fixture accidentally contains multiple ELF magics")
	}
	return elf
}

func testZipAsset(t *testing.T, name, content string) cosmoape.ZipAsset {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	assets, err := cosmoape.ZipAssetsFromImage(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(assets) != 1 {
		t.Fatalf("zip assets = %d, want 1", len(assets))
	}
	return assets[0]
}

func readZipFiles(t *testing.T, image []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(image), int64(len(image)))
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string]string)
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		if closeErr := rc.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = string(data)
	}
	return files
}
