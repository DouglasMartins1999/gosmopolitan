// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"cmd/internal/cosmoape"
	"cmd/internal/objabi"
	"cmd/internal/sys"
	"os"
	"path/filepath"
	"runtime"
)

// findAPEARM64Loader looks for the macOS ARM64 APE loader (ape-darwin-arm64.gz).
func findAPEARM64Loader() []byte {
	goroot := runtime.GOROOT()
	if goroot == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(goroot, "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "ape-darwin-arm64.gz"),
		filepath.Join(goroot, "src", "gosmopolitan", "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "ape-darwin-arm64.gz"),
		filepath.Join(goroot, "ape", "ape-darwin-arm64.gz"),
		filepath.Join(goroot, "ape", "gosmopolitan", "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "ape-darwin-arm64.gz"),
	}
	for _, loaderPath := range candidates {
		data, err := os.ReadFile(loaderPath)
		if err == nil {
			return data
		}
	}
	return nil
}

// findAPEAMD64Loader looks for the macOS amd64 APE loader (ape-darwin-amd64.gz).
func findAPEAMD64Loader() []byte {
	goroot := runtime.GOROOT()
	if goroot == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(goroot, "pkg", "tool", "darwin_amd64", "ape-darwin-amd64.gz"),
		filepath.Join(goroot, "src", "gosmopolitan", "pkg", "tool", "darwin_amd64", "ape-darwin-amd64.gz"),
		filepath.Join(goroot, "ape", "ape-darwin-amd64.gz"),
		filepath.Join(goroot, "ape", "gosmopolitan", "pkg", "tool", "darwin_amd64", "ape-darwin-amd64.gz"),
	}
	for _, loaderPath := range candidates {
		data, err := os.ReadFile(loaderPath)
		if err == nil {
			return data
		}
	}
	return nil
}

func findAPEUnixAMD64Loader() []byte {
	return cosmoape.ReadDefaultUnixLoader("linux_amd64", "ape-unix-amd64.gz")
}

func findAPEUnixARM64Loader() []byte {
	return cosmoape.ReadDefaultUnixLoader("linux_arm64", "ape-unix-arm64.gz")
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
	if cfg, ok := peTargetConfigForArch(ctxt.Arch.Family); ok && cfg.Arch == sys.AMD64 {
		peData, err := buildEmbeddedPE(ctxt, cfg, elfData)
		if err != nil {
			Exitf("cannot build embedded ape_pe: %v", err)
		}
		sym, ok, err := locateELFSymbol(elfData, apePESymbolName)
		if err != nil {
			Exitf("cannot locate ape_pe symbol: %v", err)
		}
		if ok {
			sec, err := pePlaceholderSection(elfData, sym.section)
			if err != nil {
				Exitf("cannot locate ape_pe section: %v", err)
			}
			fileOff := sec.offset + (sym.value - sec.addr)
			copy(elfData[fileOff:fileOff+uint64(len(peData))], peData)
		}
	}

	apeData, err := cosmoape.BuildSingle(cosmoape.SingleInput{
		ELF:  elfData,
		Arch: ctxt.Arch.Family,
		Loaders: cosmoape.DarwinLoaders{
			ARM64: findAPEARM64Loader(),
			AMD64: findAPEAMD64Loader(),
		},
		Unix: cosmoape.UnixLoaders{
			ARM64: findAPEUnixARM64Loader(),
			AMD64: findAPEUnixAMD64Loader(),
		},
	})
	if err != nil {
		Exitf("cannot convert output file to APE: %v", err)
	}
	if err := os.WriteFile(outfile, apeData, 0755); err != nil {
		Exitf("cannot write APE output: %v", err)
	}
}
