// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/runtime/syscall/cosmo"
	"strconv"
	"sync"
	"sync/atomic"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"
)

// Windows console emulation.
//
// On a Windows host there is no /dev/tty and no termios layer: the
// Cosmopolitan libc calls that implement those POSIX interfaces are stubs
// there. Programs built for Linux, however, routinely open /dev/tty and then
// drive it with TCGETS/TCSETS/TIOCGWINSZ ioctls (tcell, bubbletea, x/term,
// ultraviolet, ...). Without a translation they either fail to open the
// terminal or crash on a nil tty (tcell's tScreen.resize dereferences t.tty
// when Init failed).
//
// This file maps those POSIX operations onto the Win32 console API:
//
//	/dev/tty, /dev/console  -> CONIN$ + CONOUT$
//	TCGETS                  -> GetConsoleMode (emulated struct termios)
//	TCSETS[W|F]             -> SetConsoleMode
//	TIOCGWINSZ              -> GetConsoleScreenBufferInfo
//	TIOCSWINSZ              -> no-op
//
// The handles are stored in cosmoHostFileState so that reads go to the
// console input handle and writes go to the console output handle, even
// though the process only knows about a single file descriptor.

const (
	winConsoleInName  = "CONIN$"
	winConsoleOutName = "CONOUT$"
)

// cosmoConsolePollMode records POSIX VMIN==0 on a console: reads must not
// block. It is process-wide because the pending read may be issued on a
// different-but-same-console descriptor than the one being configured.
var cosmoConsolePollMode atomic.Uint32

// cosmoConsoleRawOutput records that a program asked for raw-mode output
// semantics (OPOST cleared, i.e. no NL -> CR-NL translation). It is
// process-wide because TUI libraries usually put only the *input* descriptor
// into raw mode and never touch the output one.
var cosmoConsoleRawOutput atomic.Uint32

// cosmoConsolePending buffers the UTF-8 bytes produced by a console read that
// did not fit in the caller's buffer, keyed by console handle.
var (
	cosmoConsolePendingMu sync.Mutex
	cosmoConsolePending   = make(map[uintptr][]byte)
)

// cosmoConsoleLastGoodSize remembers the last sane geometry, packed as
// cols<<32|rows.
//
// While the user drags the window border, GetConsoleScreenBufferInfo can
// briefly report an empty window (0x0). Reporting that to a TUI is fatal: it
// resizes its cell buffer to 0x0, throws away the layout and leaves the screen
// full of half-drawn content. A zero size is never a useful answer, so the last
// good geometry is repeated instead.
var cosmoConsoleLastGoodSize atomic.Uint64

func cosmoConsolePackSize(cols, rows int) uint64 {
	return uint64(uint32(cols))<<32 | uint64(uint32(rows))
}

func cosmoConsoleUnpackSize(v uint64) (cols, rows int) {
	return int(uint32(v >> 32)), int(uint32(v))
}

func cosmoHostConsoleOpenHandle(name string) (uintptr, Errno) {
	if !cosmoHostLoadKernel32Proc(&_CreateFileW, &createFileWName[0]) {
		return 0, ENOSYS
	}
	wpath, errno := cosmoHostUTF16FromString(name)
	if errno != 0 {
		return 0, errno
	}
	h := runtimeCosmoStdcallNoG(
		_CreateFileW,
		uintptr(unsafe.Pointer(&wpath[0])),
		winGenericRead|winGenericWrite,
		winFileShareRead|winFileShareWrite,
		0,
		winOpenExisting,
		winFileAttributeNormal,
		0,
	)
	if h == 0 || h == winInvalidSocket {
		return 0, cosmoHostLastFileErr()
	}
	return h, 0
}

// cosmoHostOpenConsole opens the controlling terminal. It returns a file
// descriptor that behaves like a read/write tty, backed by the console input
// and output handles.
func cosmoHostOpenConsole(path string, flags int, mode uint32) (int, Errno, bool) {
	if !cosmoHostWindows() {
		return -1, 0, false
	}
	var wantIn, wantOut bool
	switch path {
	case winConsoleInName:
		wantIn = true
	case winConsoleOutName:
		wantOut = true
	default:
		switch flags & O_ACCMODE {
		case O_WRONLY:
			wantOut = true
		case O_RDONLY:
			wantIn = true
		default:
			wantIn = true
			wantOut = true
		}
	}

	var st cosmoHostFileState
	st.path = path
	st.mode = mode
	st.isConsole = true

	if wantIn {
		h, errno := cosmoHostConsoleOpenHandle(winConsoleInName)
		if errno != 0 {
			return -1, errno, true
		}
		st.consoleIn = h
	}
	if wantOut {
		h, errno := cosmoHostConsoleOpenHandle(winConsoleOutName)
		if errno != 0 {
			if st.consoleIn != 0 && cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
				runtimeCosmoStdcallNoG(_CloseHandle, st.consoleIn)
			}
			return -1, errno, true
		}
		st.consoleOut = h
		cosmoHostConsoleEnableOutputVT(h)
	}

	fd := int(st.consoleIn)
	if fd == 0 {
		fd = int(st.consoleOut)
	}
	if fd == 0 {
		return -1, ENXIO, true
	}
	cosmoHostRegisterFile(fd, st)
	return fd, 0, true
}

// cosmoHostConsoleApplyNewlineMode adjusts the LF-translation bit of an
// output console mode from the POSIX Oflag the program asked for.
//
// POSIX output post-processing maps NL to CR-NL (ONLCR) and terminal renderers
// depend on getting the opposite: they move the cursor down with a bare LF and
// then move horizontally with a *relative* sequence, which is only correct if
// the column is preserved, exactly as every VT terminal does it.
//
// conhost's ENABLE_PROCESSED_OUTPUT does that translation implicitly. Setting
// DISABLE_NEWLINE_AUTO_RETURN turns the implicit CR off, so LF keeps the
// column.
func cosmoHostConsoleApplyNewlineMode(mode uint32, oflag uint32, known bool) uint32 {
	raw := cosmoConsoleRawOutput.Load() != 0
	if known {
		raw = raw || oflag&OPOST == 0 || oflag&ONLCR == 0
	}
	if raw {
		return mode | winDisableNewlineAutoReturn
	}
	return mode &^ winDisableNewlineAutoReturn
}

// cosmoHostConsoleEnableOutputVT turns on ANSI escape processing for a
// console output handle. TUI programs rely on it for drawing.
func cosmoHostConsoleEnableOutputVT(h uintptr) {
	if h == 0 || h == winInvalidSocket {
		return
	}
	if !cosmoHostLoadKernel32Proc(&_GetConsoleMode, &getConsoleModeName[0]) ||
		!cosmoHostLoadKernel32Proc(&_SetConsoleMode, &setConsoleModeName[0]) {
		return
	}
	var mode uint32
	if runtimeCosmoStdcallNoG(_GetConsoleMode, h, uintptr(unsafe.Pointer(&mode))) == 0 {
		return
	}
	// Raw output (no NL translation) is a process-wide property: TUI
	// libraries put the input descriptor in raw mode and never touch the
	// output one.
	want := cosmoHostConsoleApplyNewlineMode(mode, 0, false) |
		winEnableProcessedOutput | winEnableVirtualTerminalProcessing
	if want == mode {
		cosmoHostConsoleWatchResize()
		return
	}
	runtimeCosmoStdcallNoG(_SetConsoleMode, h, uintptr(want))
	cosmoHostConsoleWatchResize()
}

func cosmoHostConsoleIsConsole(h uintptr) bool {
	if h == 0 || h == winInvalidSocket {
		return false
	}
	if !cosmoHostLoadKernel32Proc(&_GetConsoleMode, &getConsoleModeName[0]) {
		return false
	}
	var mode uint32
	return runtimeCosmoStdcallNoG(_GetConsoleMode, h, uintptr(unsafe.Pointer(&mode))) != 0
}

// cosmoHostConsoleTermios fills a Linux struct termios that describes the
// current console mode. TUI libraries use it both to test for a terminal and
// as the baseline for their raw-mode settings.
func cosmoHostConsoleTermios(h uintptr, input bool, ti *Termios) Errno {
	base := Termios{
		Iflag:  ICRNL | IXON | IMAXBEL,
		Oflag:  OPOST | ONLCR,
		Cflag:  CS8 | CREAD,
		Lflag:  IEXTEN,
		Ispeed: B38400,
		Ospeed: B38400,
	}
	base.Cc[VINTR] = 3
	base.Cc[VQUIT] = 28
	base.Cc[VERASE] = 127
	base.Cc[VKILL] = 21
	base.Cc[VEOF] = 4
	base.Cc[VSTART] = 17
	base.Cc[VSTOP] = 19
	base.Cc[VSUSP] = 26
	base.Cc[VMIN] = 1
	base.Cc[VTIME] = 0

	*ti = base
	if h == 0 || h == winInvalidSocket {
		return 0
	}
	if !cosmoHostLoadKernel32Proc(&_GetConsoleMode, &getConsoleModeName[0]) {
		return 0
	}
	var mode uint32
	if runtimeCosmoStdcallNoG(_GetConsoleMode, h, uintptr(unsafe.Pointer(&mode))) == 0 {
		return 0
	}
	if !input {
		return 0
	}
	// A console in line-input mode behaves like a canonical tty.
	if mode&winEnableProcessedInput != 0 && mode&winEnableLineInput != 0 {
		ti.Lflag |= ICANON | ISIG
		ti.Cc[VEOF] = 4
		ti.Cc[VMIN] = 1
	} else {
		ti.Lflag &^= ICANON | ISIG
		ti.Iflag &^= ICRNL | IXON | IMAXBEL
		ti.Oflag &^= OPOST | ONLCR
		ti.Cc[VMIN] = 0
	}
	if mode&winEnableEchoInput != 0 {
		ti.Lflag |= ECHO | ECHONL
	}
	return 0
}

// cosmoHostConsoleSetTermios translates a Linux struct termios back into a
// console mode. When the canonical/echo bits are cleared the console is put
// into virtual-terminal input mode so key events arrive as ANSI sequences,
// which is what the TUI parsers expect.
func cosmoHostConsoleSetTermios(h uintptr, input bool, ti *Termios) Errno {
	if h == 0 || h == winInvalidSocket {
		return ENOTTY
	}
	if !cosmoHostLoadKernel32Proc(&_GetConsoleMode, &getConsoleModeName[0]) ||
		!cosmoHostLoadKernel32Proc(&_SetConsoleMode, &setConsoleModeName[0]) {
		return ENOSYS
	}
	var mode uint32
	if runtimeCosmoStdcallNoG(_GetConsoleMode, h, uintptr(unsafe.Pointer(&mode))) == 0 {
		return ENOTTY
	}
	if input {
		if ti.Lflag&ICANON != 0 {
			mode |= winEnableLineInput | winEnableProcessedInput
			if ti.Lflag&ECHO != 0 {
				mode |= winEnableEchoInput
			} else {
				mode &^= winEnableEchoInput
			}
			mode &^= winEnableVirtualTerminalInput
			// Back to cooked mode: restore the POSIX NL -> CR-NL mapping.
			cosmoConsoleRawOutput.Store(0)
		} else {
			mode &^= winEnableLineInput | winEnableEchoInput | winEnableProcessedInput
			mode &^= winEnableQuickEditMode
			mode |= winEnableVirtualTerminalInput | winEnableExtendedFlags | winEnableWindowInput
			// Raw mode also means raw output: cfmakeraw() clears OPOST, so
			// NL is no longer translated into CR-NL. Remember that for the
			// output handle, which TUI libraries usually never configure.
			if ti.Oflag&OPOST == 0 {
				cosmoConsoleRawOutput.Store(1)
			} else {
				cosmoConsoleRawOutput.Store(0)
			}
		}
		// VMIN == 0 is POSIX's "polling read" mode: reads must return
		// immediately. tcell's devTty.Drain uses it to interrupt a pending
		// read, so record it globally: the pending read may be on a
		// different descriptor for the same console.
		if ti.Cc[VMIN] == 0 {
			cosmoConsolePollMode.Store(1)
		} else {
			cosmoConsolePollMode.Store(0)
		}
		// Raw mode is what a TUI does on startup: start reporting window-size
		// changes as SIGWINCH.
		cosmoHostConsoleWatchResize()
	} else {
		mode |= winEnableProcessedOutput | winEnableVirtualTerminalProcessing
		mode = cosmoHostConsoleApplyNewlineMode(mode, ti.Oflag, true)
	}
	if runtimeCosmoStdcallNoG(_SetConsoleMode, h, uintptr(mode)) == 0 {
		return cosmoHostLastFileErr()
	}
	// A TUI just took the console over: start reporting window-size changes
	// as SIGWINCH (Windows has no native equivalent).
	if !input {
		cosmoHostConsoleWatchResize()
	}
	return 0
}

func cosmoHostConsoleQueryWinsize(h uintptr, ws *Winsize) bool {
	if h == 0 || h == winInvalidSocket {
		return false
	}
	if !cosmoHostLoadKernel32Proc(&_GetConsoleScreenBufferInfo, &getConsoleScreenBufferInfoName[0]) {
		return false
	}
	var info cosmoHostConsoleScreenBufferInfo
	if runtimeCosmoStdcallNoG(_GetConsoleScreenBufferInfo, h, uintptr(unsafe.Pointer(&info))) == 0 {
		return false
	}
	cols := int(info.Window.Right) - int(info.Window.Left) + 1
	rows := int(info.Window.Bottom) - int(info.Window.Top) + 1
	if cols <= 0 || rows <= 0 {
		// A console mid-resize can report an empty window. Never hand a 0x0
		// geometry to the caller: repeat the last good one instead, or fall
		// back to the screen buffer dimensions when there is none yet.
		if last := cosmoConsoleLastGoodSize.Load(); last != 0 {
			c, r := cosmoConsoleUnpackSize(last)
			*ws = Winsize{Row: uint16(r), Col: uint16(c)}
			return true
		}
		cols = int(info.Size.X)
		rows = int(info.Size.Y)
	}
	if cols <= 0 || rows <= 0 {
		return false
	}
	cosmoConsoleLastGoodSize.Store(cosmoConsolePackSize(cols, rows))
	*ws = Winsize{Row: uint16(rows), Col: uint16(cols)}
	return true
}

// cosmoHostConsoleEnvWinsize falls back to the conventional COLUMNS/LINES
// environment variables, then to 80x25.
func cosmoHostConsoleEnvWinsize(ws *Winsize) {
	cols := 0
	rows := 0
	if v, ok := Getenv("COLUMNS"); ok {
		cols, _ = strconv.Atoi(v)
	}
	if v, ok := Getenv("LINES"); ok {
		rows, _ = strconv.Atoi(v)
	}
	if cols <= 0 {
		cols = 80
	}
	if rows <= 0 {
		rows = 25
	}
	*ws = Winsize{Row: uint16(rows), Col: uint16(cols)}
}

// cosmoHostConsoleWinsize queries the visible window geometry of the console
// that h belongs to. Console input handles cannot be queried, so the output
// side is tried as well.
func cosmoHostConsoleWinsize(h uintptr, ws *Winsize) Errno {
	if cosmoHostConsoleQueryWinsize(h, ws) {
		return 0
	}
	if out, _ := cosmoHostConsoleHandlesFor(1); cosmoHostConsoleQueryWinsize(out, ws) {
		return 0
	}
	if hOut, errno := cosmoHostConsoleOpenHandle(winConsoleOutName); errno == 0 {
		ok := cosmoHostConsoleQueryWinsize(hOut, ws)
		if cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
			runtimeCosmoStdcallNoG(_CloseHandle, hOut)
		}
		if ok {
			return 0
		}
	}
	cosmoHostConsoleEnvWinsize(ws)
	return 0
}

func cosmoHostConsoleHandlesFor(fd int) (in, out uintptr) {
	if st, ok := cosmoHostFileStateFor(fd); ok && st.isConsole {
		return st.consoleIn, st.consoleOut
	}
	if fd < 0 || fd > 2 {
		return 0, 0
	}
	h := cosmoHostProcFileHandle(uintptr(fd))
	if h == 0 || h == winInvalidSocket {
		return 0, 0
	}
	if fd == 0 {
		return h, 0
	}
	return 0, h
}

// cosmoHostIoctlWindows handles the termios/winsize ioctls on a descriptor
// that refers to a console. It reports ok=false for descriptors that have no
// console backing so callers can fall back to the generic path.
//
// arg arrives as unsafe.Pointer, not uintptr: this function and everything it
// calls may grow the goroutine stack, and a stack copy cannot fix up a value
// that the stack map does not know is a pointer. See the note in
// cosmoHostIoctlDispatch.
func cosmoHostIoctlWindows(fd, cmd int, arg unsafe.Pointer) (r1, r2 uintptr, err Errno, ok bool) {
	if !cosmoHostWindows() {
		return 0, 0, 0, false
	}
	in, out := cosmoHostConsoleHandlesFor(fd)
	if in == 0 && out == 0 {
		return 0, 0, 0, false
	}
	consoleBacked := cosmoHostConsoleIsConsole(in) || cosmoHostConsoleIsConsole(out)

	// Only descriptors actually backed by a console are terminals. A pipe or
	// a file must fail the terminal ioctls with ENOTTY, otherwise isatty()
	// reports true for redirected standard streams and TUI programs try to
	// draw on a pipe.
	if !consoleBacked {
		switch cmd {
		case TCGETS, TCSETS, 0x5403, 0x5404, TIOCGWINSZ, 0x5414:
			return ^uintptr(0), 0, ENOTTY, true
		}
		return 0, 0, 0, false
	}

	switch cmd {
	case TCGETS:
		if arg == nil {
			return 0, 0, EFAULT, true
		}
		ti := (*Termios)(arg)
		h, input := in, true
		if h == 0 {
			h, input = out, false
		}
		cosmoHostConsoleTermios(h, input, ti)
		return 0, 0, 0, true
	case TCSETS, 0x5403, 0x5404: // TCSETS, TCSETSW, TCSETSF
		if arg == nil {
			return 0, 0, EFAULT, true
		}
		ti := (*Termios)(arg)
		if cosmoHostConsoleIsConsole(in) {
			if errno := cosmoHostConsoleSetTermios(in, true, ti); errno != 0 {
				return ^uintptr(0), 0, errno, true
			}
		}
		if cosmoHostConsoleIsConsole(out) {
			if errno := cosmoHostConsoleSetTermios(out, false, ti); errno != 0 {
				return ^uintptr(0), 0, errno, true
			}
		}
		return 0, 0, 0, true
	case TIOCGWINSZ:
		if arg == nil {
			return 0, 0, EFAULT, true
		}
		ws := (*Winsize)(arg)
		h := out
		if h == 0 {
			h = in
		}
		cosmoHostConsoleWinsize(h, ws)
		return 0, 0, 0, true
	case 0x5414: // TIOCSWINSZ
		// The console window size cannot be programmed from inside the
		// process; report success so callers that only update their own
		// bookkeeping keep working.
		return 0, 0, 0, true
	}
	return 0, 0, 0, false
}

// cosmoHostFcntlConsole emulates fcntl on a console descriptor. Console
// handles have no file status flags, so a bookkeeping field stands in for
// them: SetNonblock and the poller only need a consistent answer.
func cosmoHostFcntlConsole(fd, cmd, arg int) (int, Errno, bool) {
	if !cosmoHostWindows() {
		return 0, 0, false
	}
	st, ok := cosmoHostFileStateFor(fd)
	if !ok || !st.isConsole {
		return 0, 0, false
	}
	switch cmd {
	case F_GETFD, F_SETFD:
		return 0, 0, true
	case F_GETFL:
		flags := int(st.mode & O_ACCMODE)
		if st.nonblock {
			flags |= O_NONBLOCK
		}
		if st.mode&O_APPEND != 0 {
			flags |= O_APPEND
		}
		return flags, 0, true
	case F_SETFL:
		nonblock := arg&O_NONBLOCK != 0
		cosmoHostUpdateFileState(fd, func(cur *cosmoHostFileState) {
			cur.nonblock = nonblock
		})
		return 0, 0, true
	}
	return 0, 0, false
}

// cosmoHostIoctlDispatch is called from the syscall entry points. It handles
// the terminal ioctls and the fcntl requests the Windows console needs.
//
//go:nosplit
func cosmoHostIoctlDispatch(trap, fd, cmd, arg uintptr) (uintptr, uintptr, Errno, bool) {
	if _cosmo_hostOS&cosmo.HOSTWINDOWS == 0 {
		return 0, 0, 0, false
	}
	switch trap {
	case SYS_IOCTL:
		// Convert the pointer while still in this //go:nosplit frame. The
		// callee is ordinary Go code and may grow the goroutine stack on
		// entry; a stack copy fixes up pointer-typed slots but not a uintptr
		// that merely happens to hold an address, so a pointer derived from
		// arg *after* the copy would point into the abandoned stack and
		// every write through it would be lost (that is how TIOCGWINSZ used
		// to answer 0x0).
		return cosmoHostIoctlWindows(int(fd), int(cmd), unsafe.Pointer(arg))
	case SYS_FCNTL:
		v, errno, ok := cosmoHostFcntlConsole(int(fd), int(cmd), int(arg))
		if !ok {
			return 0, 0, 0, false
		}
		if errno != 0 {
			return ^uintptr(0), 0, errno, true
		}
		return uintptr(v), 0, 0, true
	}
	return 0, 0, 0, false
}

// cosmoHostDuplicateConsole duplicates the console handles of st and
// registers the copies under a new descriptor.
func cosmoHostDuplicateConsole(st cosmoHostFileState) (int, Errno) {
	var in, out uintptr
	if st.consoleIn != 0 {
		dup, errno := cosmoHostDuplicateConsoleHandle(st.consoleIn)
		if errno != 0 {
			return -1, errno
		}
		in = dup
	}
	if st.consoleOut != 0 {
		dup, errno := cosmoHostDuplicateConsoleHandle(st.consoleOut)
		if errno != 0 {
			if in != 0 && cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
				runtimeCosmoStdcallNoG(_CloseHandle, in)
			}
			return -1, errno
		}
		out = dup
	}
	fd := int(in)
	if fd == 0 {
		fd = int(out)
	}
	if fd == 0 {
		return -1, EBADF
	}
	st.consoleIn = in
	st.consoleOut = out
	cosmoHostRegisterFile(fd, st)
	return fd, 0
}

func cosmoHostDuplicateConsoleHandle(h uintptr) (uintptr, Errno) {
	if !cosmoHostLoadKernel32Proc(&_DuplicateHandle, &duplicateHandleName[0]) {
		return 0, ENOSYS
	}
	currentProcess := ^uintptr(0)
	var dup uintptr
	if runtimeCosmoStdcallNoG(
		_DuplicateHandle,
		currentProcess,
		h,
		currentProcess,
		uintptr(unsafe.Pointer(&dup)),
		0,
		0,
		winDuplicateSameAccess,
	) == 0 {
		return 0, cosmoHostLastFileErr()
	}
	return dup, 0
}

// cosmoHostConsoleClose releases the console handles behind fd.
func cosmoHostConsoleClose(st cosmoHostFileState) {
	cosmoHostConsoleDiscardBuffered(st.consoleIn)
	cosmoHostConsoleDiscardBuffered(st.consoleOut)
	if !cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
		return
	}
	if st.consoleIn != 0 {
		runtimeCosmoStdcallNoG(_CloseHandle, st.consoleIn)
	}
	if st.consoleOut != 0 && st.consoleOut != st.consoleIn {
		runtimeCosmoStdcallNoG(_CloseHandle, st.consoleOut)
	}
}

// cosmoHostConsoleReadUTF8 reads a console input handle as UTF-8 bytes.
//
// ReadFile() on a console handle converts the UTF-16 character produced by
// the keyboard into the console *input code page* (usually 850/437 in the
// OEM Windows terminal). The programs we run expect a UTF-8 byte stream, so
// non-ASCII input was arriving as latin1-ish bytes ("á" became 0xa0, "ç"
// 0x87, ...) and every composed character (dead keys, AltGr, cedilla) was
// garbled or dropped. ReadConsoleW returns the UTF-16 the keyboard produced,
// which is then encoded to UTF-8 here.
//
// Only whole runes are returned: when the caller's buffer is too small for
// the next character, the remaining bytes stay in the pending queue so a
// UTF-8 sequence is never split across two Read calls.
func cosmoHostConsoleReadUTF8(h uintptr, p []byte) (int, Errno, bool) {
	cosmoConsolePendingMu.Lock()
	if pending := cosmoConsolePending[h]; len(pending) != 0 {
		n := copy(p, pending)
		if n == len(pending) {
			delete(cosmoConsolePending, h)
		} else {
			cosmoConsolePending[h] = pending[n:]
		}
		cosmoConsolePendingMu.Unlock()
		return n, 0, true
	}
	cosmoConsolePendingMu.Unlock()

	if !cosmoHostLoadKernel32Proc(&_ReadConsoleW, &readConsoleWName[0]) {
		return 0, ENOSYS, true
	}

	units := len(p) / 3
	if units < 8 {
		// Read a decent chunk so a burst of keys is not truncated; the
		// surplus is buffered below.
		units = 32
	}
	if units > 256 {
		units = 256
	}
	buf := make([]uint16, units)
	var done uint32
	r1, werr := runtimeCosmoStdcallBlockingErr(
		_ReadConsoleW, h,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		uintptr(unsafe.Pointer(&done)),
		0,
	)
	if r1 == 0 {
		return 0, cosmoHostErrnoFromWin32(werr), true
	}
	if done == 0 {
		return 0, 0, true
	}

	text := utf16.Decode(buf[:done])

	// Encode the whole chunk to UTF-8 first, then hand out as many bytes as
	// fit. The descriptor is a byte stream, so splitting inside a rune is
	// legal as long as the leftover bytes are delivered by the next read.
	enc := make([]byte, 0, len(text)*3)
	for _, r := range text {
		enc = utf8.AppendRune(enc, r)
	}
	n := copy(p, enc)
	if n < len(enc) {
		cosmoConsolePendingMu.Lock()
		cosmoConsolePending[h] = append(cosmoConsolePending[h], enc[n:]...)
		cosmoConsolePendingMu.Unlock()
	}
	return n, 0, true
}

// cosmoHostConsoleReadable reports whether the console input queue holds
// pending events. It is used by the epoll emulation so that cancel readers
// keep making progress.
func cosmoHostConsoleReadable(h uintptr) bool {
	if h == 0 || h == winInvalidSocket {
		return false
	}
	cosmoConsolePendingMu.Lock()
	if len(cosmoConsolePending[h]) != 0 {
		cosmoConsolePendingMu.Unlock()
		return true
	}
	cosmoConsolePendingMu.Unlock()
	if !cosmoHostLoadKernel32Proc(&_GetNumberOfConsoleInputEvents, &getNumberOfConsoleInputEventsName[0]) {
		return false
	}
	var n uint32
	if runtimeCosmoStdcallNoG(_GetNumberOfConsoleInputEvents, h, uintptr(unsafe.Pointer(&n))) == 0 {
		return true
	}
	return n != 0
}

// cosmoHostConsoleDiscardBuffered drops any UTF-8 bytes buffered for a
// console handle. Called when the descriptor is closed.
func cosmoHostConsoleDiscardBuffered(h uintptr) {
	cosmoConsolePendingMu.Lock()
	delete(cosmoConsolePending, h)
	cosmoConsolePendingMu.Unlock()
}

// cosmoHostWaitConsoleInput blocks until the console input queue has records
// (or until the descriptor switches to POSIX polling mode). It returns false
// when the caller must report EAGAIN instead of reading.
//
// A console input handle becomes signaled as soon as input records are
// available, so WaitForSingleObject is a proper readiness wait. The timeout
// slices keep the call re-checking the POSIX flags: tcell's devTty.Drain sets
// VMIN=0 / O_NONBLOCK and relies on the pending read returning.
//
// fd may be a standard descriptor that was not opened through /dev/tty
// (bubbletea reads os.Stdin when it already is a terminal); such descriptors
// have no bookkeeping entry, so only the process-wide panic mode is honored.
func cosmoHostWaitConsoleInput(fd int, h uintptr) bool {
	if !cosmoHostLoadKernel32Proc(&_WaitForSingleObject, &waitForSingleObjectName[0]) {
		// Without the wait primitive, fall back to a plain blocking read
		// rather than failing every read: no input would ever be delivered.
		return cosmoHostConsoleReadable(h) || cosmoHostFileBlocks(fd)
	}
	for {
		if cosmoHostConsoleReadable(h) {
			return true
		}
		if cosmoConsolePollMode.Load() != 0 {
			return false
		}
		if fd > 2 {
			cur, still := cosmoHostFileStateFor(fd)
			if !still || !cur.isConsole {
				return false
			}
			if cur.nonblock {
				return false
			}
		}
		ret, _ := runtimeCosmoStdcallBlockingErr(_WaitForSingleObject, h, 50)
		if ret == winWaitFailed {
			// Same rationale as above: keep reading instead of spinning.
			return true
		}
	}
}

// cosmoHostFileBlocks reports whether a console descriptor is in blocking
// mode. It is used only as a fallback when the readiness primitives are
// unavailable.
func cosmoHostFileBlocks(fd int) bool {
	cur, ok := cosmoHostFileStateFor(fd)
	if !ok || !cur.isConsole {
		return false
	}
	return !cur.nonblock && cosmoConsolePollMode.Load() == 0
}

// cosmoHostConsoleWriteBytes writes UTF-8 output to a console handle.
//
// WriteFile() on a console handle interprets the bytes with the console
// output code page, so UTF-8 text (box-drawing characters, emoji, accented
// file names) turns into mojibake on the default OEM page. WriteConsoleW
// takes UTF-16 instead, which renders correctly regardless of the code page
// and still honours ANSI escape sequences when VT processing is enabled.
//
// It returns the number of input bytes consumed.
func cosmoHostConsoleWriteBytes(h uintptr, p []byte) (int, Errno) {
	if h == 0 || h == winInvalidSocket {
		return 0, EIO
	}
	if !cosmoHostLoadKernel32Proc(&_WriteConsoleW, &writeConsoleWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_GetConsoleMode, &getConsoleModeName[0]) {
		return 0, ENOSYS
	}
	var mode uint32
	if runtimeCosmoStdcallNoG(_GetConsoleMode, h, uintptr(unsafe.Pointer(&mode))) == 0 {
		return 0, ENOTTY
	}

	written := 0
	for written < len(p) {
		chunk := p[written:]
		if len(chunk) > 8192 {
			chunk = chunk[:8192]
			// Never split a UTF-8 sequence across chunks.
			for len(chunk) > 1 && chunk[len(chunk)-1]&0xc0 == 0x80 {
				chunk = chunk[:len(chunk)-1]
			}
		}
		text := string(chunk)
		utf16Text := utf16.Encode([]rune(text))
		if len(utf16Text) == 0 {
			continue
		}
		var done uint32
		if runtimeCosmoStdcallNoG(
			_WriteConsoleW,
			h,
			uintptr(unsafe.Pointer(&utf16Text[0])),
			uintptr(len(utf16Text)),
			uintptr(unsafe.Pointer(&done)),
			0,
		) == 0 {
			if written != 0 {
				return written, 0
			}
			return 0, cosmoHostLastFileErr()
		}
		// WriteConsoleW reports UTF-16 code units. Map them back to bytes so
		// callers that loop on the returned count make progress.
		if int(done) >= len(utf16Text) {
			return len(p), 0
		}
		units := 0
		byteCount := 0
		for i := 0; i < len(text) && units < int(done); {
			_, size := utf8.DecodeRuneInString(text[i:])
			i += size
			byteCount = i
			units++
		}
		written += byteCount
	}
	return written, 0
}
