// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package filepathlite

import (
	"internal/cosmo"
	"internal/stringslite"
)

// windowsHostPath rewrites a Windows-style path into the slash-rooted
// virtual filesystem exposed by Cosmopolitan APE binaries when they run on
// a Windows host.  The syscall layer maps "/c/..." back to "C:\...", so the
// resulting path behaves like a normal absolute Unix path for every caller
// (Clean, Join, Dir, Base, Split, ...).
//
//	`C:\tmp\a`   -> `/c/tmp/a`
//	`C:/tmp/a`   -> `/c/tmp/a`
//	`\\?\C:\a`   -> `/c/a`
//	`a\b`        -> `a/b`
//
// Paths that are not drive-letter paths and do not contain backslashes are
// returned unchanged, so Unix hosts and Unix-style paths are unaffected.
// UNC and device paths (`\\server\share`, `\\?\UNC\...`) are passed through
// untouched; they are not supported by the Windows host layer.
func windowsHostPath(path string) string {
	if !cosmo.IsWindows() || path == "" {
		return path
	}
	if len(path) >= 4 && path[0] == '\\' && path[1] == '\\' && path[2] == '?' && path[3] == '\\' {
		rest := path[4:]
		if len(rest) >= 3 && rest[1] == ':' && isWindowsSep(rest[2]) {
			path = rest
		} else {
			return path
		}
	}
	if len(path) >= 3 && path[1] == ':' && isWindowsSep(path[2]) && isWindowsDrive(path[0]) {
		c := path[0]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		out := make([]byte, 0, len(path))
		out = append(out, '/', c)
		for i := 2; i < len(path); i++ {
			if path[i] == '\\' {
				out = append(out, '/')
			} else {
				out = append(out, path[i])
			}
		}
		return string(out)
	}
	if stringslite.IndexByte(path, '\\') >= 0 && !isWindowsDevicePath(path) {
		out := []byte(path)
		for i := range out {
			if out[i] == '\\' {
				out[i] = '/'
			}
		}
		return string(out)
	}
	return path
}

func isWindowsSep(c byte) bool { return c == '\\' || c == '/' }

func isWindowsDrive(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// isWindowsDevicePath reports whether path is a Windows device or UNC path
// that must be handed to the host unchanged.
func isWindowsDevicePath(path string) bool {
	return len(path) >= 2 && path[0] == '\\' && path[1] == '\\'
}
