// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !faketime && cosmo && (amd64 || arm64)

package runtime

import _ "unsafe"

func walltime() (sec int64, nsec int32)

// time_now should remain available for external linkname users, but on cosmo
// both Darwin architectures can share the same walltime+nanotime policy.
//
//go:linkname time_now time.now
func time_now() (sec int64, nsec int32, mono int64) {
	sec, nsec = walltime()
	return sec, nsec, nanotime()
}
