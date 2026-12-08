// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package os

import (
	"internal/cosmo"
	"internal/stringslite"
	"runtime"
)

func executable() (string, error) {
	if runtime.GOOS != "cosmo" {
		return "", ErrNotExist
	}
	if len(Args) == 0 || Args[0] == "" {
		path, err := Readlink("/proc/self/exe")
		if err == nil {
			return stringslite.TrimSuffix(path, " (deleted)"), nil
		}
		return "", ErrNotExist
	}
	if executableIsWindowsAbsPath(Args[0]) {
		if executableIsExecutable(Args[0]) == nil {
			return Args[0], nil
		}
		path, err := Readlink("/proc/self/exe")
		if err == nil {
			return stringslite.TrimSuffix(path, " (deleted)"), nil
		}
		return Args[0], nil
	}
	if Args[0][0] == '/' {
		if executableIsExecutable(Args[0]) == nil {
			return Args[0], nil
		}
		path, err := Readlink("/proc/self/exe")
		if err == nil {
			return stringslite.TrimSuffix(path, " (deleted)"), nil
		}
		return Args[0], nil
	}
	for i := 1; i < len(Args[0]); i++ {
		if IsPathSeparator(Args[0][i]) || Args[0][i] == '\\' {
			cwd, cwdErr := Getwd()
			if cwdErr != nil {
				return "", cwdErr
			}
			exePath := cwd + string(PathSeparator) + Args[0]
			if executableIsExecutable(exePath) == nil {
				return exePath, nil
			}
			break
		}
	}
	for _, dir := range executablePathList(Getenv("PATH")) {
		if len(dir) == 0 {
			dir = "."
		}
		if !IsPathSeparator(dir[0]) {
			cwd, cwdErr := Getwd()
			if cwdErr != nil {
				return "", cwdErr
			}
			dir = cwd + string(PathSeparator) + dir
		}
		exePath := dir + string(PathSeparator) + Args[0]
		switch executableIsExecutable(exePath) {
		case nil:
			return exePath, nil
		case ErrPermission:
			return "", ErrPermission
		}
	}
	path, err := Readlink("/proc/self/exe")
	if err == nil {
		return stringslite.TrimSuffix(path, " (deleted)"), nil
	}
	return "", ErrNotExist
}

func executableIsWindowsAbsPath(path string) bool {
	return len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/')
}

func executablePathList(pathList string) []string {
	if pathList == "" {
		return nil
	}
	sep := byte(PathListSeparator)
	if cosmo.IsWindows() {
		sep = ';'
	}
	n := 1
	for i := 0; i < len(pathList); i++ {
		if pathList[i] == sep {
			n++
		}
	}
	start := 0
	a := make([]string, n)
	na := 0
	for i := 0; i+1 <= len(pathList) && na+1 < n; i++ {
		if pathList[i] == sep {
			a[na] = pathList[start:i]
			na++
			start = i + 1
		}
	}
	a[na] = pathList[start:]
	return a[:na+1]
}

func executableIsExecutable(path string) error {
	stat, err := Stat(path)
	if err != nil {
		return err
	}
	mode := stat.Mode()
	if !mode.IsRegular() {
		return ErrPermission
	}
	if executableIsWindowsAbsPath(path) || cosmo.IsWindows() {
		return nil
	}
	if (mode & 0111) == 0 {
		return ErrPermission
	}
	return nil
}
