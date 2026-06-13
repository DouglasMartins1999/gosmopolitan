// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package work

import (
	"cmd/go/internal/base"
	"cmd/go/internal/cfg"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

var cosmoMultiarchOrder = []string{"amd64", "arm64"}

func isCosmoMultiarchBuild() bool {
	return cfg.Goos == "cosmo" && strings.Contains(cfg.Goarch, ",")
}

func runCosmoMultiarchBuild(ctx context.Context, cmd *base.Command, args []string) {
	arches, err := parseCosmoMultiarch(cfg.Goarch)
	if err != nil {
		base.Fatalf("go: %v", err)
	}
	if cfg.BuildBuildmode != "" && cfg.BuildBuildmode != "default" && cfg.BuildBuildmode != "exe" {
		base.Fatalf("go: GOARCH=%s is only supported for executable cosmo builds, not -buildmode=%s", cfg.Goarch, cfg.BuildBuildmode)
	}

	rawArgs := cosmoMultiarchBuildArgs(args)
	buildArgs, explicitO, err := stripBuildOutputFlag(rawArgs)
	if err != nil {
		base.Fatalf("go: %v", err)
	}

	workDir := "$WORK"
	if !cfg.BuildN {
		tmp, err := os.MkdirTemp(cfg.Getenv("GOTMPDIR"), "go-cosmo-multiarch")
		if err != nil {
			base.Fatalf("go: creating work dir: %v", err)
		}
		if !filepath.IsAbs(tmp) {
			abs, err := filepath.Abs(tmp)
			if err != nil {
				os.RemoveAll(tmp)
				base.Fatalf("go: creating work dir: %v", err)
			}
			tmp = abs
		}
		workDir = tmp
		if !cfg.BuildWork {
			defer os.RemoveAll(workDir)
		}
	}
	if cfg.BuildX || cfg.BuildWork {
		fmt.Fprintf(os.Stderr, "WORK=%s\n", workDir)
	}

	outSpec := classifyCosmoMultiarchOutput(cfg.BuildO, explicitO)
	archDirs := make(map[string]string)
	for _, arch := range arches {
		archDir := filepath.Join(workDir, arch)
		archDirs[arch] = archDir
		if !cfg.BuildN {
			if err := os.MkdirAll(archDir, 0777); err != nil {
				base.Fatalf("go: creating work dir: %v", err)
			}
		}
		subOut := outSpec.subBuildOutput(archDir)
		subArgs := []string{"build"}
		if subOut != "" {
			subArgs = append(subArgs, "-o", subOut)
		}
		subArgs = append(subArgs, buildArgs...)
		if err := runCosmoArchBuild(ctx, arch, subArgs); err != nil {
			base.Fatalf("go: cosmo/%s build failed: %v", arch, err)
		}
	}
	if cfg.BuildN {
		return
	}

	groups, err := collectCosmoMultiarchOutputs(arches, archDirs, outSpec)
	if err != nil {
		base.Fatalf("go: %v", err)
	}
	if len(groups) == 0 {
		return
	}
	for _, group := range groups {
		if err := combineCosmoMultiarchOutput(group); err != nil {
			base.Fatalf("go: %v", err)
		}
	}
}

func parseCosmoMultiarch(s string) ([]string, error) {
	parts := strings.Split(s, ",")
	seen := make(map[string]bool)
	for _, part := range parts {
		if part == "" || strings.TrimSpace(part) != part {
			return nil, fmt.Errorf("invalid GOARCH list %q", s)
		}
		switch part {
		case "amd64", "arm64":
			if seen[part] {
				return nil, fmt.Errorf("duplicate GOARCH %q in %q", part, s)
			}
			seen[part] = true
		default:
			return nil, fmt.Errorf("unsupported cosmo multiarch GOARCH %q", part)
		}
	}
	if len(seen) < 2 {
		return nil, fmt.Errorf("GOARCH=%s is not a multiarch build", s)
	}
	var arches []string
	for _, arch := range cosmoMultiarchOrder {
		if seen[arch] {
			arches = append(arches, arch)
		}
	}
	return arches, nil
}

func cosmoMultiarchBuildArgs(args []string) []string {
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "build" {
			return append([]string(nil), os.Args[i+1:]...)
		}
	}
	return append([]string(nil), args...)
}

func stripBuildOutputFlag(args []string) ([]string, bool, error) {
	out := args[:0]
	explicitO := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			out = append(out, args[i:]...)
			break
		}
		if arg == "-o" {
			explicitO = true
			i++
			if i >= len(args) {
				return nil, false, fmt.Errorf("flag needs an argument: -o")
			}
			continue
		}
		if strings.HasPrefix(arg, "-o=") {
			explicitO = true
			continue
		}
		out = append(out, arg)
	}
	return append([]string(nil), out...), explicitO, nil
}

type cosmoMultiarchOutputKind int

const (
	cosmoMultiarchDefaultOutput cosmoMultiarchOutputKind = iota
	cosmoMultiarchFileOutput
	cosmoMultiarchDirOutput
)

type cosmoMultiarchOutputSpec struct {
	kind cosmoMultiarchOutputKind
	path string
}

func classifyCosmoMultiarchOutput(path string, explicitO bool) cosmoMultiarchOutputSpec {
	if path == "" || base.IsNull(path) {
		return cosmoMultiarchOutputSpec{kind: cosmoMultiarchDefaultOutput}
	}
	if fi, err := os.Stat(path); (err == nil && fi.IsDir()) ||
		strings.HasSuffix(path, "/") ||
		strings.HasSuffix(path, string(os.PathSeparator)) {
		if !explicitO {
			base.Fatalf("go: build output %q already exists and is a directory", path)
		}
		return cosmoMultiarchOutputSpec{kind: cosmoMultiarchDirOutput, path: path}
	}
	return cosmoMultiarchOutputSpec{kind: cosmoMultiarchFileOutput, path: path}
}

func (s cosmoMultiarchOutputSpec) subBuildOutput(archDir string) string {
	switch s.kind {
	case cosmoMultiarchFileOutput:
		return filepath.Join(archDir, "a.out")
	case cosmoMultiarchDirOutput, cosmoMultiarchDefaultOutput:
		return archDir + string(os.PathSeparator)
	default:
		return ""
	}
}

func runCosmoArchBuild(ctx context.Context, arch string, args []string) error {
	goTool, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, goTool, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = cosmoArchEnv(arch)
	if cfg.BuildX || cfg.BuildN {
		fmt.Fprintf(os.Stderr, "GOOS=cosmo GOARCH=%s %s %s\n", arch, goTool, strings.Join(quoteArgs(args), " "))
		if cfg.BuildN {
			return nil
		}
	}
	return cmd.Run()
}

func cosmoArchEnv(arch string) []string {
	env := os.Environ()
	env = setEnv(env, "GOOS", "cosmo")
	env = setEnv(env, "GOARCH", arch)
	if cfg.GOROOT != "" {
		env = setEnv(env, "GOROOT", cfg.GOROOT)
	}
	return env
}

func setEnv(env []string, key, value string) []string {
	prefix := key + "="
	for i, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			env[i] = prefix + value
			return env
		}
	}
	return append(env, prefix+value)
}

func quoteArgs(args []string) []string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		if arg == "" || strings.ContainsAny(arg, " \t\n\"'()<>;&|") {
			quoted[i] = fmt.Sprintf("%q", arg)
		} else {
			quoted[i] = arg
		}
	}
	return quoted
}

type cosmoMultiarchOutputGroup struct {
	target string
	files  map[string]string
}

func collectCosmoMultiarchOutputs(arches []string, archDirs map[string]string, spec cosmoMultiarchOutputSpec) ([]cosmoMultiarchOutputGroup, error) {
	switch spec.kind {
	case cosmoMultiarchFileOutput:
		files := make(map[string]string)
		for _, arch := range arches {
			files[arch] = filepath.Join(archDirs[arch], "a.out")
		}
		return []cosmoMultiarchOutputGroup{{target: spec.path, files: files}}, nil
	case cosmoMultiarchDirOutput, cosmoMultiarchDefaultOutput:
		namesByArch := make(map[string]map[string]bool)
		for _, arch := range arches {
			names, err := executableNamesInDir(archDirs[arch])
			if err != nil {
				return nil, err
			}
			namesByArch[arch] = names
		}
		var names []string
		for name := range namesByArch[arches[0]] {
			names = append(names, name)
		}
		sort.Strings(names)
		var groups []cosmoMultiarchOutputGroup
		for _, name := range names {
			files := make(map[string]string)
			for _, arch := range arches {
				if !namesByArch[arch][name] {
					return nil, fmt.Errorf("cosmo/%s build did not produce %s", arch, name)
				}
				files[arch] = filepath.Join(archDirs[arch], name)
			}
			target := name
			if spec.kind == cosmoMultiarchDirOutput {
				target = filepath.Join(spec.path, name)
			}
			groups = append(groups, cosmoMultiarchOutputGroup{target: target, files: files})
		}
		return groups, nil
	default:
		return nil, fmt.Errorf("internal error: unknown cosmo multiarch output kind")
	}
}

func executableNamesInDir(dir string) (map[string]bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make(map[string]bool)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() {
			names[entry.Name()] = true
		}
	}
	return names, nil
}

func combineCosmoMultiarchOutput(group cosmoMultiarchOutputGroup) error {
	args := []string{base.Tool("cosmoape"), "combine", "-o", group.target}
	for _, arch := range cosmoMultiarchOrder {
		path := group.files[arch]
		if path == "" {
			continue
		}
		args = append(args, path)
	}
	if cfg.BuildX || cfg.BuildN {
		fmt.Fprintf(os.Stderr, "%s\n", strings.Join(quoteArgs(args), " "))
		if cfg.BuildN {
			return nil
		}
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
