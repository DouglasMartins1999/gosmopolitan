// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix || (js && wasm) || wasip1

package filepath

import (
	"internal/cosmo"
	"runtime"
	"strings"
)

// HasPrefix exists for historical compatibility and should not be used.
//
// Deprecated: HasPrefix does not respect path boundaries and
// does not ignore case when required.
func HasPrefix(p, prefix string) bool {
	return strings.HasPrefix(p, prefix)
}

func splitList(path string) []string {
	if path == "" {
		return []string{}
	}
	if runtime.GOOS == "cosmo" && cosmo.IsWindows() {
		return splitListWindows(path)
	}
	return strings.Split(path, string(ListSeparator))
}

// splitListWindows splits a PATH/GOPATH-style list using Windows semantics:
// elements are separated by ';' and may be quoted to embed a separator.
func splitListWindows(path string) []string {
	var l []string
	for path != "" {
		var elem string
		if path[0] == '"' {
			path = path[1:]
			if i := strings.IndexByte(path, '"'); i >= 0 {
				elem, path = path[:i], path[i+1:]
			} else {
				elem, path = path, ""
			}
			if i := strings.IndexByte(path, ';'); i >= 0 {
				path = path[i+1:]
			} else {
				path = ""
			}
		} else if i := strings.IndexByte(path, ';'); i >= 0 {
			elem, path = path[:i], path[i+1:]
		} else {
			elem, path = path, ""
		}
		l = append(l, elem)
	}
	return l
}

func abs(path string) (string, error) {
	return unixAbs(path)
}

func join(elem []string) string {
	// If there's a bug here, fix the logic in ./path_plan9.go too.
	for i, e := range elem {
		if e != "" {
			return Clean(strings.Join(elem[i:], string(Separator)))
		}
	}
	return ""
}

func sameWord(a, b string) bool {
	return a == b
}
