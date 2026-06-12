// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"cmd/internal/cosmoape"
	"cmd/internal/objabi"
	"os"
	"path/filepath"
	"runtime"
)

// findAPEM1Loader looks for the macOS ARM64 APE loader (ape-m1.gz).
func findAPEM1Loader() []byte {
	goroot := runtime.GOROOT()
	if goroot == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(goroot, "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "ape-m1.gz"),
		filepath.Join(goroot, "src", "gosmopolitan", "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "ape-m1.gz"),
		filepath.Join(goroot, "ape", "gosmopolitan", "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "ape-m1.gz"),
		filepath.Join(goroot, "ape", "ape-m1.gz"),
	}
	for _, loaderPath := range candidates {
		data, err := os.ReadFile(loaderPath)
		if err == nil {
			return data
		}
	}
	return nil
}

// findAPEX86_64Loader looks for the macOS x86_64 APE loader (ape-x86_64.gz).
func findAPEX86_64Loader() []byte {
	goroot := runtime.GOROOT()
	if goroot == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(goroot, "pkg", "tool", "darwin_amd64", "ape-x86_64.gz"),
		filepath.Join(goroot, "src", "gosmopolitan", "pkg", "tool", "darwin_amd64", "ape-x86_64.gz"),
		filepath.Join(goroot, "ape", "gosmopolitan", "pkg", "tool", "darwin_amd64", "ape-x86_64.gz"),
		filepath.Join(goroot, "ape", "ape-x86_64.gz"),
	}
	for _, loaderPath := range candidates {
		data, err := os.ReadFile(loaderPath)
		if err == nil {
			return data
		}
	}
	return nil
}

func (ctxt *Link) convertToAPE() {
	if ctxt.HeadType != objabi.Hcosmo {
		return
	}

	outfile := *flagOutfile
	if outfile == "" {
		return
	}

	elfData, err := os.ReadFile(outfile)
	if err != nil {
		Exitf("cannot read output file for APE conversion: %v", err)
	}

	apeData, err := cosmoape.BuildSingle(cosmoape.SingleInput{
		ELF:  elfData,
		Arch: ctxt.Arch.Family,
		Loaders: cosmoape.DarwinLoaders{
			ARM64: findAPEM1Loader(),
			AMD64: findAPEX86_64Loader(),
		},
	})
	if err != nil {
		Exitf("cannot convert output file to APE: %v", err)
	}
	if err := os.WriteFile(outfile, apeData, 0755); err != nil {
		Exitf("cannot write APE output: %v", err)
	}
}
