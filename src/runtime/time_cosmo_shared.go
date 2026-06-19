// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !faketime && cosmo && (amd64 || arm64)

package runtime

import _ "unsafe"

//go:linkname nanotime
//go:nosplit
func nanotime() int64 {
	if cosmoDarwinTimeReady() {
		return cosmoDarwinNanotime()
	}
	return nanotime1()
}
