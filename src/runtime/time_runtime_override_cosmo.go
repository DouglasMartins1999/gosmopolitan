// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package runtime

//go:nosplit
func timeRuntimeNowOverride() (sec int64, nsec int32, mono int64, ok bool) {
	if !cosmoDarwinTimeReady() {
		return 0, 0, 0, false
	}
	sec, nsec = cosmoDarwinWalltime()
	return sec, nsec, cosmoDarwinNanotime(), true
}
