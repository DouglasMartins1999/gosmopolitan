// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix

package exec

import (
	"errors"
	"internal/syscall/unix"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

// ErrNotFound is the error resulting if a path search failed to find an executable file.
var ErrNotFound = errors.New("executable file not found in $PATH")

func findExecutable(file string) error {
	d, err := os.Stat(file)
	if err != nil {
		return err
	}
	m := d.Mode()
	if m.IsDir() {
		return syscall.EISDIR
	}
	if runtime.GOOS == "cosmo" && (isWindowsAbsPath(file) || syscall.CosmoHostWindows()) {
		return nil
	}
	err = unix.Eaccess(file, unix.X_OK)
	// ENOSYS means Eaccess is not available or not implemented.
	// EPERM can be returned by Linux containers employing seccomp.
	// In both cases, fall back to checking the permission bits.
	if err == nil || (err != syscall.ENOSYS && err != syscall.EPERM) {
		return err
	}
	if m&0111 != 0 {
		return nil
	}
	return fs.ErrPermission
}

func lookPath(file string) (string, error) {
	// NOTE(rsc): I wish we could use the Plan 9 behavior here
	// (only bypass the path if file begins with / or ./ or ../)
	// but that would not match all the Unix shells.

	if err := validateLookPath(file); err != nil {
		return "", &Error{file, err}
	}

	win := runtime.GOOS == "cosmo" && syscall.CosmoHostWindows()
	names := lookPathNames(file, win)

	if strings.Contains(file, "/") || win && (isWindowsAbsPath(file) || strings.Contains(file, `\`)) {
		for _, name := range names {
			if err := findExecutable(name); err == nil {
				return name, nil
			} else if len(names) == 1 {
				return "", &Error{file, err}
			}
		}
		return "", &Error{file, ErrNotFound}
	}
	if win {
		for _, name := range names {
			path := filepath.Join(".", name)
			if err := findExecutable(path); err == nil {
				return path, nil
			}
		}
	}
	path := os.Getenv("PATH")
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			// Unix shell semantics: path element "" means "."
			dir = "."
		}
		for _, name := range names {
			path := filepath.Join(dir, name)
			if err := findExecutable(path); err == nil {
				if !filepath.IsAbs(path) {
					if execerrdot.Value() != "0" {
						return path, &Error{file, ErrDot}
					}
					execerrdot.IncNonDefault()
				}
				return path, nil
			}
		}
	}
	return "", &Error{file, ErrNotFound}
}

// lookPathNames returns the candidate file names to try.  On a Windows host
// an extensionless name is also tried with the extensions used by the
// portable toolchain (".exe") and by Cosmopolitan binaries (".com").
func lookPathNames(file string, win bool) []string {
	if !win || hasWindowsExt(file) {
		return []string{file}
	}
	return []string{file, file + ".exe", file + ".com"}
}

// hasWindowsExt reports whether the final element of name already contains a
// dot, in which case Windows does not append an extension.
func hasWindowsExt(name string) bool {
	for i := len(name) - 1; i >= 0; i-- {
		switch name[i] {
		case '/', '\\':
			return false
		case '.':
			return true
		}
	}
	return false
}

func isWindowsAbsPath(path string) bool {
	return len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/')
}

// lookExtensions is a no-op on non-Windows platforms, since
// they do not restrict executables to specific extensions.
func lookExtensions(path, dir string) (string, error) {
	return path, nil
}
