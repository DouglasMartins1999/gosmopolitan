// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo && (dragonfly || freebsd || linux)

package runtime

// lock_futex.go is shared between the cosmo port and real Linux/BSD builds.
// On cosmo the note/sema primitives can be routed through the host libc when
// the APE is running on Darwin, which is decided at run time by
// runtimeCosmoUsesDarwinSync. Real Linux/BSD builds have none of that
// machinery, so provide inert fallbacks: the predicate is always false and
// the helpers below are therefore never reached.

func runtimeCosmoUsesDarwinSync() bool { return false }

func cosmoDarwinSemacreate(mp *m) {}

func cosmoDarwinSemasleep(ns int64) int32 {
	throw("runtime: cosmoDarwinSemasleep called on a non-cosmo build")
	return 0
}

func cosmoDarwinSemawakeup(mp *m) {}

func cosmoDarwinNotewakeup(n *note) {}

func cosmoDarwinNotesleep(n *note) {}

func cosmoDarwinNotetsleepInternal(n *note, ns int64) bool { return false }
