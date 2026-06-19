// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !faketime && cosmo && (amd64 || arm64)

package runtime

//go:nosplit
func cosmoDarwinTimeReady() bool {
	if !cosmoIsDarwin() {
		return false
	}
	if libc___syslib == 0 {
		return false
	}
	return runtimeInitTime != 0
}
