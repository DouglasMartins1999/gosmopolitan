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
	fmt.Fprintf(os.Stderr, "usage:\n")
	fmt.Fprintf(os.Stderr, "  go tool cosmoape -o output.com [flags] input.elf [input2.elf...]\n")
	fmt.Fprintf(os.Stderr, "  go tool cosmoape build -o output.com [flags] input.elf [input2.elf...]\n")
	fmt.Fprintf(os.Stderr, "  go tool cosmoape inspect input.com\n")
	fmt.Fprintf(os.Stderr, "  go tool cosmoape dump-prologue input.com\n")
	os.Exit(2)
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("cosmoape: ")
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "build":
			runBuild(os.Args[2:])
			return
		case "inspect":
			runInspect(os.Args[2:])
			return
		case "dump-prologue":
			runDumpPrologue(os.Args[2:])
			return
		case "-h", "-help", "--help", "help":
			usage()
		}
	}
	runBuild(os.Args[1:])
}

func runBuild(args []string) {
	var out string
	var loaderAMD64 string
	var loaderARM64 string
	var unixOnly bool
	var strategyFlag string
	var debugMagic bool
	var customShell string
	var customShellFile string
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	fs.StringVar(&out, "o", "", "output APE path")
	fs.StringVar(&loaderAMD64, "loader-amd64", "", "gzip-compressed Darwin amd64 APE loader")
	fs.StringVar(&loaderARM64, "loader-arm64", "", "gzip-compressed Darwin arm64 APE loader")
	fs.BoolVar(&unixOnly, "unix-only", false, "use jartsr Unix-only APE magic and omit PE/Windows headers")
	fs.StringVar(&strategyFlag, "strategy", "auto", "output strategy: auto, ape, apelink, elf, pe, macho")
	fs.BoolVar(&debugMagic, "debug-magic", false, "use APEDBG magic to force shell fallback")
	fs.StringVar(&customShell, "custom-sh-code", "", "shell code inserted near the start of the APE prologue")
	fs.StringVar(&customShellFile, "custom-sh-file", "", "file containing shell code inserted near the start of the APE prologue")
	fs.Usage = usage
	if err := fs.Parse(args); err != nil {
		log.Fatal(err)
	}
	if out == "" || fs.NArg() == 0 {
		usage()
	}
	if customShellFile != "" {
		data, err := os.ReadFile(customShellFile)
		if err != nil {
			log.Fatal(err)
		}
		if customShell != "" && len(data) != 0 {
			customShell += "\n"
		}
		customShell += string(data)
	}

	var inputs []cosmoape.Input
	for _, arg := range fs.Args() {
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
		Inputs:      inputs,
		Loaders:     loaders,
		Support:     support,
		Strategy:    strategy,
		DebugMagic:  debugMagic,
		CustomShell: customShell,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(out, ape, 0755); err != nil {
		log.Fatal(err)
	}
}

func runInspect(args []string) {
	fs := flag.NewFlagSet("inspect", flag.ExitOnError)
	fs.Usage = usage
	if err := fs.Parse(args); err != nil {
		log.Fatal(err)
	}
	if fs.NArg() != 1 {
		usage()
	}
	image, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	info, err := cosmoape.Inspect(image)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("magic: %q\n", info.Magic)
	fmt.Printf("shell_offset: %d\n", info.ShellOffset)
	fmt.Printf("printf_elf_headers: %d\n", len(info.PrintfELFHeaders))
	for i, h := range info.PrintfELFHeaders {
		fmt.Printf("printf_elf_header[%d]: offset=%d machine=0x%x phoff=%d phnum=%d\n", i, h.Offset, h.Machine, h.Phoff, h.Phnum)
	}
	fmt.Printf("dd_spans: %d\n", len(info.DDSpans))
	fmt.Printf("loader_cache_version: %s\n", info.LoaderCacheVersion)
	fmt.Printf("custom_shell: %t\n", info.HasCustomShell)
}

func runDumpPrologue(args []string) {
	fs := flag.NewFlagSet("dump-prologue", flag.ExitOnError)
	fs.Usage = usage
	if err := fs.Parse(args); err != nil {
		log.Fatal(err)
	}
	if fs.NArg() != 1 {
		usage()
	}
	image, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	prologue, err := cosmoape.DumpPrologue(image)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := os.Stdout.Write(prologue); err != nil {
		log.Fatal(err)
	}
	if len(prologue) == 0 || prologue[len(prologue)-1] != '\n' {
		fmt.Println()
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
