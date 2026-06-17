// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

func adjustFileLimit(lim *Rlimit) {
	if !CosmoDarwinHost() {
		return
	}
	const darwinCosmoMaxFilesPerProc = 10240
	if lim.Max > 0 && lim.Cur > darwinCosmoMaxFilesPerProc {
		lim.Cur = darwinCosmoMaxFilesPerProc
	}
}
