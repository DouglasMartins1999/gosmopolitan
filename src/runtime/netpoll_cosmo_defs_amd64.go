// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

const _ETIMEDOUT = 0x3c

// Darwin kqueue/kevent shim declarations.
// The implementations live in sys_cosmo_amd64.s (Darwin branch).
// The Linux path uses epoll in netpoll_cosmo_epoll.go and never
// calls these.

//go:noescape
func kqueue() int32

//go:noescape
func kevent(kq int32, ch *keventt, nch int32, ev *keventt, nev int32, ts *timespec) int32
