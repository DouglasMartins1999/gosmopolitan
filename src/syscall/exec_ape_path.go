// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix

package syscall

import (
	"strings"
	"unsafe"
)

func cosmoHostCString(p *byte) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + uintptr(n))) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func cosmoHostJoinPath(base, name string) string {
	if name == "" {
		return ""
	}
	if len(name) > 0 && name[0] == '/' {
		return name
	}
	if base == "" {
		return name
	}
	if strings.HasSuffix(base, "/") {
		return base + name
	}
	return base + "/" + name
}

func cosmoHostResolvePath(path *byte, dir *byte) string {
	name := cosmoHostCString(path)
	if name == "" {
		return ""
	}
	return cosmoHostJoinPath(cosmoHostCString(dir), name)
}

func cosmoHostIsAPEPath(name string) bool {
	if name == "" {
		return false
	}
	fd, err := Open(name, O_RDONLY, 0)
	if err != nil {
		return false
	}
	defer Close(fd)

	var hdr [8]byte
	n, err := Read(fd, hdr[:])
	if err != nil || n < len(hdr) {
		return false
	}
	switch string(hdr[:]) {
	case "MZqFpD='", "jartsr='", "APEDBG='":
		return true
	default:
		return false
	}
}

func cosmoHostIsAPE(path *byte, dir *byte) bool {
	return cosmoHostIsAPEPath(cosmoHostResolvePath(path, dir))
}
