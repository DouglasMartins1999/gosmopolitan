// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"sync"
	"sync/atomic"
)

// Windows has no SIGWINCH.
//
// The console reports a window-size change only as a WINDOW_BUFFER_SIZE_EVENT
// record in the input queue (verified with GetNumberOfConsoleInputEvents: a
// resize immediately queues one record). Nothing in the Win32 model turns that
// record into a signal, and a program that reads the terminal as a byte stream
// never looks at event records, so the event is simply dropped.
//
// Terminal UIs (tcell, bubbletea) install a SIGWINCH handler and re-layout on
// it, so on the Windows host they never learn that the window changed size and
// keep drawing their old geometry -- harmless when the window grows (the extra
// area just stays blank), destructive when it shrinks: lines of the old width
// wrap onto the next row and the whole screen turns to garbage.
//
// This watcher polls the visible window geometry and raises SIGWINCH for the
// process when it changes. It starts the first time a program takes the
// console over for VT drawing (raw mode or ANSI output), so programs that
// never do are unaffected.

var (
	cosmoConsoleResizeOnce sync.Once
	// cosmoConsoleLastSize packs the last reported geometry as cols<<32|rows.
	cosmoConsoleLastSize atomic.Uint64
)

const cosmoConsoleResizePollNs = 150 * 1000 * 1000 // 150ms

func cosmoHostConsoleWatchResize() {
	cosmoConsoleResizeOnce.Do(func() {
		go cosmoHostConsoleResizeLoop()
	})
}

func cosmoHostConsoleResizeLoop() {
	// A dedicated handle keeps working even after the program closes its own
	// /dev/tty descriptor on exit.
	out, errno := cosmoHostConsoleOpenHandle(winConsoleOutName)
	if errno != 0 || out == 0 || out == winInvalidSocket {
		return
	}
	var ws Winsize
	if !cosmoHostConsoleQueryWinsize(out, &ws) {
		return
	}
	cosmoConsoleLastSize.Store(cosmoConsolePackWinsize(ws))
	for {
		cosmoHostSleepNs(cosmoConsoleResizePollNs)
		var cur Winsize
		if !cosmoHostConsoleQueryWinsize(out, &cur) {
			continue
		}
		if packed := cosmoConsolePackWinsize(cur); cosmoConsoleLastSize.Swap(packed) != packed {
			runtimeCosmoSignalSend(uint32(SIGWINCH))
		}
	}
}

func cosmoConsolePackWinsize(ws Winsize) uint64 {
	return uint64(ws.Col)<<32 | uint64(ws.Row)
}
