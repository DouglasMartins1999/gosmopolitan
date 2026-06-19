// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

//go:nosplit
func cosmoDarwinCPUCount() int32 {
	ret, out := sysctlbynameInt32DarwinHost(&cosmoDarwinHWNCPU[0])
	if ret >= 0 && out > 0 {
		return out
	}
	return 0
}
