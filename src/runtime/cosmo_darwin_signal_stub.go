// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo

package runtime

//go:nosplit
func sigToDarwinHost(sig uint32) (uint32, bool) {
	return sig, true
}

//go:nosplit
func sigFromDarwinHost(sig uint32) uint32 {
	return sig
}

//go:nosplit
func sigsetCosmoToDarwin(word uint32) uint32 {
	return word
}

//go:nosplit
func sigsetDarwinToCosmo(word uint32) uint32 {
	return word
}
