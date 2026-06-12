// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"cmd/internal/cosmoape"
	"cmd/internal/sys"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"os"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: go tool cosmoape -o output.com [flags] input.elf [input2.elf...]\n")
	flag.PrintDefaults()
	os.Exit(2)
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("cosmoape: ")

	var out string
	var loaderAMD64 string
	var loaderARM64 string
	var unixOnly bool
	var strategyFlag string
	flag.StringVar(&out, "o", "", "output APE path")
	flag.StringVar(&loaderAMD64, "loader-amd64", "", "gzip-compressed Darwin amd64 APE loader")
	flag.StringVar(&loaderARM64, "loader-arm64", "", "gzip-compressed Darwin arm64 APE loader")
	flag.BoolVar(&unixOnly, "unix-only", false, "use jartsr Unix-only APE magic and omit PE/Windows headers")
	flag.StringVar(&strategyFlag, "strategy", "auto", "output strategy: auto, ape, apelink, elf, pe, macho")
	flag.Usage = usage
	flag.Parse()
	if out == "" || flag.NArg() == 0 {
		usage()
	}

	var inputs []cosmoape.Input
	for _, arg := range flag.Args() {
		elfData, err := os.ReadFile(arg)
		if err != nil {
			log.Fatal(err)
		}
		inputs = append(inputs, cosmoape.Input{
			ELF:  elfData,
			Arch: archFromELF(elfData),
		})
	}
	loaders := cosmoape.DarwinLoaders{
		AMD64: readOptional(loaderAMD64),
		ARM64: readOptional(loaderARM64),
	}
	support := cosmoape.DefaultSupport
	if unixOnly {
		support = cosmoape.SupportUnix | cosmoape.SupportXNU
	}
	strategy, err := parseStrategy(strategyFlag)
	if err != nil {
		log.Fatal(err)
	}
	ape, err := cosmoape.Build(cosmoape.BuildConfig{
		Inputs:   inputs,
		Loaders:  loaders,
		Support:  support,
		Strategy: strategy,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(out, ape, 0755); err != nil {
		log.Fatal(err)
	}
}

func parseStrategy(s string) (cosmoape.Strategy, error) {
	switch s {
	case "", "auto":
		return cosmoape.StrategyAuto, nil
	case "ape":
		return cosmoape.StrategyAPE, nil
	case "apelink", "native-auto":
		return cosmoape.StrategyApelink, nil
	case "elf":
		return cosmoape.StrategyELF, nil
	case "pe":
		return cosmoape.StrategyPE, nil
	case "macho":
		return cosmoape.StrategyMacho, nil
	default:
		return cosmoape.StrategyAuto, fmt.Errorf("unknown strategy %q", s)
	}
}

func readOptional(path string) []byte {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return data
}

func archFromELF(elf []byte) sys.ArchFamily {
	if len(elf) < 20 {
		log.Fatalf("input is too small to be an ELF64 executable")
	}
	switch binary.LittleEndian.Uint16(elf[18:20]) {
	case 0xB7:
		return sys.ARM64
	case 0x3E:
		return sys.AMD64
	default:
		log.Fatalf("unsupported ELF machine 0x%x", binary.LittleEndian.Uint16(elf[18:20]))
	}
	panic("unreachable")
}
