// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package runtime

// kqueue constants for Darwin host (not available in defs_cosmo_arm64.go).
const (
	_ETIMEDOUT = 0x3c

	_EV_ADD    = 0x1
	_EV_DELETE = 0x2
	_EV_ENABLE = 0x4
	_EV_CLEAR  = 0x20
	_EV_ERROR  = 0x4000
	_EV_EOF    = 0x8000

	_EVFILT_READ  = -0x1
	_EVFILT_WRITE = -0x2
	_EVFILT_USER  = -0xa
	_EVFILT_PROC  = -0x5

	_NOTE_TRIGGER = 0x1000000
	_NOTE_EXIT    = 0x80000000
)

// keventt is the Darwin kevent structure.
type keventt struct {
	ident  uint64
	filter int16
	flags  uint16
	fflags uint32
	data   int64
	udata  *byte
}

// kqueue/kevent syscall wrappers (implemented in sys_cosmo_arm64.s).
func kqueue() int32

//go:noescape
func kevent(kq int32, ch *keventt, nch int32, ev *keventt, nev int32, ts *timespec) int32
