// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements accept for platforms that provide a fast path for
// setting SetNonblock and CloseOnExec.

//go:build cosmo || dragonfly || freebsd || linux || netbsd || openbsd

package poll

import "syscall"

// Wrapper around the accept system call that marks the returned file
// descriptor as nonblocking and close-on-exec.
func accept(s int) (int, syscall.Sockaddr, string, error) {
	if syscall.CosmoDarwinHost() {
		// Darwin hosts don't provide the Linux/Cosmo accept4 flag contract.
		ns, sa, err := AcceptFunc(s)
		if err == nil {
			syscall.CloseOnExec(ns)
		}
		if err != nil {
			return -1, nil, "accept", err
		}
		if err = syscall.SetNonblock(ns, true); err != nil {
			CloseFunc(ns)
			return -1, nil, "setnonblock", err
		}
		return ns, sa, "", nil
	}
	ns, sa, err := Accept4Func(s, syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC)
	if err != nil {
		return -1, nil, "accept4", err
	}
	return ns, sa, "", nil
}
