// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package os

import (
	"syscall"
	"time"
)

func init() {
	cosmoWaitForProcess = cosmoWaitForProcessImpl
}

// cosmoWaitForProcessImpl polls wait4 with WNOHANG until the process exits.
// This is a workaround for Cosmopolitan's wait4 not waking up when a child
// process is killed from another thread.
// Returns the pid and status if the process was reaped, or 0 if not.
func cosmoWaitForProcessImpl(pid int) error {
	for {
		var status syscall.WaitStatus
		var rusage syscall.Rusage
		ret, _ := syscall.Wait4(pid, &status, syscall.WNOHANG, &rusage)
		if ret > 0 {
			cosmoReapedPid = ret
			cosmoReapedStatus = status
			cosmoReapedRusage = rusage
			return nil
		}
		time.Sleep(5 * time.Millisecond)
	}
}
