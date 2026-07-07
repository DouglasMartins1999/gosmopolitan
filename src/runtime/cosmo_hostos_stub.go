// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo

package runtime

//go:nosplit
func runtimeCosmoIsDarwinHost() bool {
	return false
}

//go:nosplit
func cosmoIsWindows() bool {
	return false
}

//go:nosplit
func CosmoHostOS() uint32 {
	return 0
}
