// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && !arm64

package runtime

//go:nosplit
func runtimeCosmoUsesDarwinSync() bool {
	return false
}

//go:nosplit
func cosmoDarwinCPUCount() int32 {
	return 0
}

//go:nosplit
func cosmoDarwinSemacreate(*m) {
}

//go:nosplit
func cosmoDarwinSemasleep(int64) int32 {
	return -1
}

//go:nosplit
func cosmoDarwinSemawakeup(*m) {
}

func cosmoDarwinNotewakeup(*note) {
}

func cosmoDarwinNotesleep(*note) {
}

//go:nosplit
//go:nowritebarrier
func cosmoDarwinNotetsleepInternal(*note, int64) bool {
	return false
}

func sigNoteSetup(*note) {
	throw("sigNoteSetup")
}

func sigNoteSleep(*note) {
	throw("sigNoteSleep")
}

func sigNoteWakeup(*note) {
	throw("sigNoteWakeup")
}

// net_cosmoDarwinGetifaddrs is not available on non-arm64.
//
//go:linkname net_cosmoDarwinGetifaddrs runtime.net_cosmoDarwinGetifaddrs
//go:nosplit
func net_cosmoDarwinGetifaddrs() uintptr {
	return 0
}

// net_cosmoDarwinFreeifaddrs is not available on non-arm64.
//
//go:linkname net_cosmoDarwinFreeifaddrs runtime.net_cosmoDarwinFreeifaddrs
//go:nosplit
func net_cosmoDarwinFreeifaddrs() uintptr {
	return 0
}
