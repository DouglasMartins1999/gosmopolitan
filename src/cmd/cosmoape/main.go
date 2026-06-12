// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"cmd/internal/cosmoape"
	"cmd/internal/sys"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage:\n")
	fmt.Fprintf(os.Stderr, "  go tool cosmoape -o output.com [flags] input.elf|input.com [input2...]\n")
	fmt.Fprintf(os.Stderr, "  go tool cosmoape build -o output.com [flags] input.elf|input.com [input2...]\n")
	fmt.Fprintf(os.Stderr, "  go tool cosmoape combine -o output.com [flags] app_amd64.com app_arm64.com\n")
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
		case "combine":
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
	var assets []cosmoape.ZipAsset
	for _, arg := range fs.Args() {
		image, err := os.ReadFile(arg)
		if err != nil {
			log.Fatal(err)
		}
		input, err := cosmoape.InputFromImage(image)
		if err != nil {
			log.Fatalf("%s: %v", arg, err)
		}
		inputs = append(inputs, input)
		if len(image) < 4 || string(image[:4]) != "\x7fELF" {
			more, err := cosmoape.ZipAssetsFromImage(image)
			if err != nil {
				log.Fatalf("%s: %v", arg, err)
			}
			assets = append(assets, more...)
		}
	}
	loaders := cosmoape.DarwinLoaders{
		AMD64: readLoader(loaderAMD64, "darwin_amd64", "ape-x86_64.gz"),
		ARM64: readLoader(loaderARM64, "darwin_arm64", "ape-m1.gz"),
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
		Assets:      assets,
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
		fmt.Printf("printf_elf_header[%d]: offset=%d machine=0x%x arch=%s phoff=%d phnum=%d\n", i, h.Offset, h.Machine, archName(h.Machine), h.Phoff, h.Phnum)
	}
	if inputs, err := cosmoape.InputsFromAPE(image); err == nil {
		fmt.Printf("payloads: %d\n", len(inputs))
		for i, input := range inputs {
			fmt.Printf("payload[%d]: arch=%s size=%d\n", i, inputArchName(input.Arch), len(input.ELF))
		}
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

func readLoader(path, toolDir, name string) []byte {
	if path != "" {
		return readOptional(path)
	}
	for _, candidate := range defaultLoaderPaths(toolDir, name) {
		if data, err := os.ReadFile(candidate); err == nil {
			return data
		}
	}
	return nil
}

func defaultLoaderPaths(toolDir, name string) []string {
	goroot := runtime.GOROOT()
	return []string{
		filepath.Join(goroot, "pkg", "tool", toolDir, name),
		filepath.Join(goroot, "src", "gosmopolitan", "pkg", "tool", toolDir, name),
		filepath.Join(goroot, "ape", "gosmopolitan", "pkg", "tool", toolDir, name),
	}
}

func archName(machine uint16) string {
	switch machine {
	case 0xB7:
		return "arm64"
	case 0x3E:
		return "amd64"
	default:
		return "unknown"
	}
}

func inputArchName(arch sys.ArchFamily) string {
	switch arch {
	case sys.ARM64:
		return "arm64"
	case sys.AMD64:
		return "amd64"
	default:
		return fmt.Sprintf("arch(%d)", arch)
	}
}
