// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

//go:nosplit
func sigToDarwinHost(sig uint32) (uint32, bool) {
	if !cosmoIsDarwin() {
		return sig, true
	}
	switch sig {
	case 7:
		return 10, true
	case 10:
		return 30, true
	case 12:
		return 31, true
	case 16:
		return 0, false
	case 17:
		return 20, true
	case 18:
		return 19, true
	case 19:
		return 17, true
	case 20:
		return 18, true
	case 23:
		return 16, true
	case 29:
		return 23, true
	case 30:
		return 0, false
	case 31:
		return 12, true
	default:
		if sig >= 32 {
			return 0, false
		}
		return sig, true
	}
}

//go:nosplit
func sigFromDarwinHost(sig uint32) uint32 {
	if !cosmoIsDarwin() {
		return sig
	}
	switch sig {
	case 10:
		return 7
	case 12:
		return 31
	case 16:
		return 23
	case 17:
		return 19
	case 18:
		return 20
	case 19:
		return 18
	case 20:
		return 17
	case 23:
		return 29
	case 30:
		return 10
	case 31:
		return 12
	default:
		return sig
	}
}

//go:nosplit
func sigsetCosmoToDarwin(word uint32) uint32 {
	if !cosmoIsDarwin() {
		return word
	}
	var out uint32
	for sig := uint32(1); sig < 32; sig++ {
		if word&(1<<sig) == 0 {
			continue
		}
		if dsig, ok := sigToDarwinHost(sig); ok && dsig < 32 {
			out |= 1 << dsig
		}
	}
	return out
}

//go:nosplit
func sigsetDarwinToCosmo(word uint32) uint32 {
	if !cosmoIsDarwin() {
		return word
	}
	var out uint32
	for dsig := uint32(1); dsig < 32; dsig++ {
		if word&(1<<dsig) == 0 {
			continue
		}
		if csig := sigFromDarwinHost(dsig); csig < 32 {
			out |= 1 << csig
		}
	}
	return out
}
