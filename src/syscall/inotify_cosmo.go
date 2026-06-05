// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Inotify emulation on Darwin host using kqueue.
//
// This file implements Linux inotify_* syscalls by translating them to
// Darwin kqueue/kevent calls. The emulation is designed to be compatible
// with github.com/fsnotify/fsnotify's inotify backend.
//
//go:build cosmo

package syscall

import (
	"sync"
	"unsafe"

	"internal/runtime/syscall/cosmo"
)

// Darwin syscall numbers for kqueue/kevent.
const (
	darwinSYS_KQUEUE = 362
	darwinSYS_KEVENT = 363
	darwinSYS_CLOSE  = 6
	darwinF_GETFL    = 3
	darwinF_SETFL    = 4
)

// keventt is the Darwin kevent structure (arm64).
type keventt struct {
	Ident  uint64
	Filter int16
	Flags  uint32
	Fflags uint32
	Data   int64
	Udata  uintptr
}

// fileSnap holds minimal info about a directory entry for snapshot comparison.
type fileSnap struct {
	modTime int64 // mtime in nanoseconds
	size    int64
	mode    uint32
	isDir   bool
}

// inotifyWatch represents a single path being watched.
type inotifyWatch struct {
	wd       uint32
	path     string
	fd       int // open file descriptor of the watched path
	isDir    bool
	mask     uint32 // requested inotify mask
	prevSnap map[string]fileSnap // snapshot for directory diffing
}

// inotifyInstance represents a single inotify file descriptor.
type inotifyInstance struct {
	readFD  int // read end of pipe, returned to user
	writeFD int // write end of pipe, events written here
	kqFD    int // kqueue file descriptor

	mux     sync.Mutex
	closed  bool
	watches map[uint32]*inotifyWatch // wd -> watch
	paths   map[string]uint32        // path -> wd
	nextWd  uint32
	done    chan struct{}
}

// Global registry of inotify instances, keyed by readFD.
// Uses sync.Map for nosplit-safe lookups from RawSyscall6.
var (
	inotifyRegistry sync.Map // int -> *inotifyInstance
)

// inotifyRegister adds an instance to the global registry.
func inotifyRegister(inst *inotifyInstance) {
	inotifyRegistry.Store(inst.readFD, inst)
}

// inotifyLookup finds an instance by its readFD.
func inotifyLookup(readFD int) *inotifyInstance {
	v, ok := inotifyRegistry.Load(readFD)
	if !ok {
		return nil
	}
	return v.(*inotifyInstance)
}

// inotifyUnregister removes an instance from the global registry.
func inotifyUnregister(readFD int) {
	inotifyRegistry.Delete(readFD)
}

// handleInotifySyscall dispatches inotify syscalls to the emulation layer.
// This function IS nosplit (to stay within the nosplit stack budget when
// called from RawSyscall6/Syscall). It delegates to non-nosplit functions
// which have their own stack growth checks.
//
//go:nosplit
func handleInotifySyscall(trap, a1, a2, a3 uintptr) (uintptr, uintptr, Errno) {
	switch trap {
	case SYS_INOTIFY_INIT1:
		return emulatedInotifyInit1(int(a1))
	case SYS_INOTIFY_ADD_WATCH:
		return emulatedInotifyAddWatch(int(a1), a2, uint32(a3))
	case SYS_INOTIFY_RM_WATCH:
		return emulatedInotifyRmWatch(int(a1), uint32(a2))
	}
	return 0, 0, ENOSYS
}

// emulatedInotifyInit1 creates a new inotify instance.
// This is called from Syscall6 (non-nosplit context).
func emulatedInotifyInit1(flags int) (uintptr, uintptr, Errno) {
	// Create a pipe for the event stream.
	var fds [2]int32
	// Use Darwin pipe syscall.
	ret, _, errno := cosmo.RawSyscallDarwin(
		darwinSYS_PIPE,
		uintptr(unsafe.Pointer(&fds[0])),
		0, 0, 0, 0, 0,
	)
	if ret != 0 {
		return 0, 0, Errno(errno)
	}
	readFD := int(fds[0])
	writeFD := int(fds[1])

	// Set nonblocking on the write end so event delivery never blocks the watcher goroutine.
	setNonblock(writeFD)

	// Create kqueue.
	kqRet, _, kqErrno := cosmo.RawSyscallDarwin(darwinSYS_KQUEUE, 0, 0, 0, 0, 0, 0)
	if int32(kqRet) < 0 {
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(readFD), 0, 0, 0, 0, 0)
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(writeFD), 0, 0, 0, 0, 0)
		return 0, 0, Errno(kqErrno)
	}
	kqFD := int(kqRet)

	// Set nonblocking on kqueue fd.
	setNonblock(kqFD)

	// Set CLOEXEC if requested.
	if flags&IN_CLOEXEC != 0 {
		setCloexec(readFD)
		setCloexec(writeFD)
		setCloexec(kqFD)
	}

	inst := &inotifyInstance{
		readFD:  readFD,
		writeFD: writeFD,
		kqFD:    kqFD,
		watches: make(map[uint32]*inotifyWatch),
		paths:   make(map[string]uint32),
		nextWd:  1,
		done:    make(chan struct{}),
	}

	inotifyRegister(inst)

	// Start the event loop goroutine.
	go inst.eventLoop()

	return uintptr(readFD), 0, 0
}

// emulatedInotifyAddWatch adds a watch to an inotify instance.
// This is called from Syscall6 (non-nosplit context).
func emulatedInotifyAddWatch(fd int, pathname uintptr, mask uint32) (uintptr, uintptr, Errno) {
	inst := inotifyLookup(fd)
	if inst == nil {
		return 0, 0, EBADF
	}

	path := goString(pathname)
	if path == "" {
		return 0, 0, EINVAL
	}

	// Resolve to absolute path.
	absPath := absPath(path)
	if absPath == "" {
		return 0, 0, EINVAL
	}

	// Open the path to get an fd for kqueue.
	// Use Darwin openat syscall.
	pathBytes, err := BytePtrFromString(absPath)
	if err != nil {
		return 0, 0, EINVAL
	}
	ret, _, openErrno := cosmo.RawSyscallDarwin(
		darwinSYS_OPENAT,
		uintptr(^uint(1)), // AT_FDCWD = -2 as unsigned
		uintptr(unsafe.Pointer(pathBytes)),
		uintptr(0), // O_RDONLY
		0, 0, 0,
	)
	if int32(ret) < 0 {
		return 0, 0, Errno(openErrno)
	}
	pathFD := int(ret)

	// Determine if it's a directory.
	var st Stat_t
	if err := Fstat(pathFD, &st); err != nil {
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(pathFD), 0, 0, 0, 0, 0)
		return 0, 0, EINVAL
	}
	isDir := st.Mode&S_IFDIR != 0

	// If the path is a directory and the user didn't specify IN_ONLYDIR,
	// we still treat it as a directory watch.
	if isDir && mask&IN_ONLYDIR != 0 {
		// Already a directory, OK.
	}

	inst.mux.Lock()

	// Check if already watching this path.
	if existingWd, ok := inst.paths[absPath]; ok {
		// Update mask for existing watch.
		inst.watches[existingWd].mask |= mask & IN_MASK_ADD
		if mask&IN_MASK_ADD == 0 {
			inst.watches[existingWd].mask = mask
		}
		inst.mux.Unlock()
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(pathFD), 0, 0, 0, 0, 0)
		return uintptr(existingWd), 0, 0
	}

	wd := inst.nextWd
	inst.nextWd++

	w := &inotifyWatch{
		wd:    wd,
		path:  absPath,
		fd:    pathFD,
		isDir: isDir,
		mask:  mask,
	}
	inst.watches[wd] = w
	inst.paths[absPath] = wd

	inst.mux.Unlock()

	// Register with kqueue.
	// We monitor: NOTE_WRITE, NOTE_DELETE, NOTE_RENAME, NOTE_ATTRIB, NOTE_EXTEND
	kqFlags := uint32(NOTE_DELETE | NOTE_WRITE | NOTE_EXTEND | NOTE_ATTRIB | NOTE_LINK | NOTE_RENAME | NOTE_REVOKE)
	if err := inst.registerKqueueWatch(pathFD, kqFlags, wd); err != nil {
		inst.mux.Lock()
		delete(inst.watches, wd)
		delete(inst.paths, absPath)
		inst.mux.Unlock()
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(pathFD), 0, 0, 0, 0, 0)
		return 0, 0, EINVAL
	}

	// For directories, take an initial snapshot.
	if isDir {
		w.prevSnap = dirSnapshot(absPath)
	}

	return uintptr(wd), 0, 0
}

// emulatedInotifyRmWatch removes a watch from an inotify instance.
// This is called from Syscall6 (non-nosplit context).
func emulatedInotifyRmWatch(fd int, wd uint32) (uintptr, uintptr, Errno) {
	inst := inotifyLookup(fd)
	if inst == nil {
		return 0, 0, EBADF
	}

	inst.mux.Lock()
	w, ok := inst.watches[wd]
	if !ok {
		inst.mux.Unlock()
		return 0, 0, EINVAL
	}

	delete(inst.watches, wd)
	delete(inst.paths, w.path)
	inst.mux.Unlock()

	// Unregister from kqueue and close the fd.
	inst.unregisterKqueueWatch(w.fd)
	cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(w.fd), 0, 0, 0, 0, 0)

	// Send IN_IGNORED event.
	inst.sendInotifyEvent(wd, IN_IGNORED, 0, "")

	return uintptr(0), 0, 0
}

// Close closes an inotify instance and all its resources.
func (inst *inotifyInstance) Close() error {
	inst.mux.Lock()
	if inst.closed {
		inst.mux.Unlock()
		return nil
	}
	inst.closed = true
	inst.mux.Unlock()

	close(inst.done)

	// Close all watches.
	inst.mux.Lock()
	for _, w := range inst.watches {
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(w.fd), 0, 0, 0, 0, 0)
	}
	inst.watches = nil
	inst.paths = nil
	inst.mux.Unlock()

	// Close kqueue.
	cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(inst.kqFD), 0, 0, 0, 0, 0)
	// Close write end of pipe. This causes:
	// 1. eventLoop to get EPIPE and exit
	// 2. fsnotify's readEvents to get EOF (all writers gone) and exit
	cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(inst.writeFD), 0, 0, 0, 0, 0)
	// Note: readFD is closed by the caller (the close syscall path).

	return nil
}

// registerKqueueWatch registers a file descriptor with kqueue.
func (inst *inotifyInstance) registerKqueueWatch(pathFD int, flags uint32, wd uint32) error {
	var ev keventt
	ev.Ident = uint64(pathFD)
	ev.Filter = EVFILT_VNODE
	ev.Flags = EV_ADD | EV_ENABLE
	ev.Fflags = flags
	ev.Data = 0
	ev.Udata = uintptr(wd)

	ret, _, errno := cosmo.RawSyscallDarwin(
		darwinSYS_KEVENT,
		uintptr(inst.kqFD),
		uintptr(unsafe.Pointer(&ev)),
		1, // nchanges
		0, // eventlist
		0, // nevents
		0, // timeout
	)
	if ret < 0 {
		return Errno(errno)
	}
	return nil
}

// unregisterKqueueWatch removes a file descriptor from kqueue.
func (inst *inotifyInstance) unregisterKqueueWatch(pathFD int) {
	var ev keventt
	ev.Ident = uint64(pathFD)
	ev.Filter = EVFILT_VNODE
	ev.Flags = EV_DELETE

	cosmo.RawSyscallDarwin(
		darwinSYS_KEVENT,
		uintptr(inst.kqFD),
		uintptr(unsafe.Pointer(&ev)),
		1, 0, 0, 0,
	)
}

// eventLoop is the main event loop that reads kqueue events and translates
// them to inotify events, writing them to the pipe.
func (inst *inotifyInstance) eventLoop() {
	var events [64]keventt

	for {
		select {
		case <-inst.done:
			return
		default:
		}

		// Poll kqueue with a short timeout so we can check for done.
		var ts Timespec
		ts.Sec = 0
		ts.Nsec = 100_000_000 // 100ms

		n, _, errno := cosmo.RawSyscallDarwin(
			darwinSYS_KEVENT,
			uintptr(inst.kqFD),
			0, // changelist
			0, // nchanges
			uintptr(unsafe.Pointer(&events[0])),
			uintptr(len(events)),
			uintptr(unsafe.Pointer(&ts)),
		)
		if n < 0 {
			if Errno(errno) == EINTR {
				continue
			}
			// Error or closed.
			return
		}

		for i := 0; i < int(n); i++ {
			ev := &events[i]

			if ev.Flags&EV_ERROR != 0 {
				continue
			}

			// The Udata field carries the watch descriptor.
			wd := uint32(ev.Udata)

			inst.mux.Lock()
			w, ok := inst.watches[wd]
			inst.mux.Unlock()
			if !ok {
				continue
			}

			// Translate kqueue event to inotify mask.
			inMask := kqueueToInotify(ev.Fflags, w.isDir)
			if inMask == 0 {
				continue
			}

			// For directories, detect specific file changes via snapshot diff.
			if w.isDir && (ev.Fflags&(NOTE_WRITE|NOTE_EXTEND)) != 0 {
				inst.handleDirSnapshotDiff(w)
			} else {
				// Send the event for the watched path itself.
				name := basename(w.path)
				if w.isDir {
					name = ""
				}
				inst.sendInotifyEvent(wd, inMask, 0, name)
			}

			// If the watch was for DELETE_SELF or MOVE_SELF, remove it.
			if inMask&(IN_DELETE_SELF|IN_MOVE_SELF) != 0 {
				inst.mux.Lock()
				if _, exists := inst.watches[wd]; exists {
					delete(inst.watches, wd)
					delete(inst.paths, w.path)
				}
				inst.mux.Unlock()
				inst.unregisterKqueueWatch(w.fd)
				cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(w.fd), 0, 0, 0, 0, 0)
			}
		}
	}
}

// handleDirSnapshotDiff detects file-level changes in a watched directory
// by comparing the current snapshot with the previous one.
func (inst *inotifyInstance) handleDirSnapshotDiff(w *inotifyWatch) {
	currentSnap := dirSnapshot(w.path)

	inst.mux.Lock()
	prevSnap := w.prevSnap
	w.prevSnap = currentSnap
	inst.mux.Unlock()

	if prevSnap == nil {
		return
	}

	// Find new and modified files.
	for name, curInfo := range currentSnap {
		prevInfo, existed := prevSnap[name]
		if !existed {
			// New file created.
			var inMask uint32 = IN_CREATE
			if curInfo.isDir {
				inMask |= IN_ISDIR
			}
			inst.sendInotifyEvent(w.wd, inMask, 0, name)
		} else {
			// File existed before - check for modifications.
			if curInfo.modTime != prevInfo.modTime || curInfo.size != prevInfo.size {
				inst.sendInotifyEvent(w.wd, IN_MODIFY, 0, name)
			}
			if curInfo.mode != prevInfo.mode {
				inst.sendInotifyEvent(w.wd, IN_ATTRIB, 0, name)
			}
		}
	}

	// Find deleted files.
	for name := range prevSnap {
		if _, exists := currentSnap[name]; !exists {
			inst.sendInotifyEvent(w.wd, IN_DELETE, 0, name)
		}
	}
}

// sendInotifyEvent writes an inotify event to the pipe.
func (inst *inotifyInstance) sendInotifyEvent(wd uint32, mask uint32, cookie uint32, name string) {
	inst.mux.Lock()
	if inst.closed {
		inst.mux.Unlock()
		return
	}
	inst.mux.Unlock()

	nameBytes := []byte(name)
	nameLen := uint32(len(nameBytes))
	// inotify_event is padded to sizeof(struct inotify_event) = 16 bytes.
	eventLen := SizeofInotifyEvent + int(nameLen)
	if nameLen > 0 {
		eventLen++ // null terminator
	}
	// Pad to next multiple of SizeofInotifyEvent.
	if eventLen%SizeofInotifyEvent != 0 {
		eventLen += SizeofInotifyEvent - eventLen%SizeofInotifyEvent
	}

	buf := make([]byte, eventLen)

	// Write inotify_event header.
	*(*int32)(unsafe.Pointer(&buf[0])) = int32(wd)
	*(*uint32)(unsafe.Pointer(&buf[4])) = mask
	*(*uint32)(unsafe.Pointer(&buf[8])) = cookie
	*(*uint32)(unsafe.Pointer(&buf[12])) = nameLen

	// Write name.
	if nameLen > 0 {
		copy(buf[SizeofInotifyEvent:], nameBytes)
		buf[SizeofInotifyEvent+nameLen] = 0 // null terminator
	}

	// Write to pipe. Non-blocking, so if the pipe is full we drop the event
	// and send IN_Q_OVERFLOW instead.
	_, _, errno := cosmo.RawSyscallDarwin(
		4, // SYS_WRITE_DARWIN
		uintptr(inst.writeFD),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		0, 0, 0,
	)
	if errno != 0 {
		// Pipe full or error - send overflow event.
		overflowBuf := make([]byte, SizeofInotifyEvent)
		*(*int32)(unsafe.Pointer(&overflowBuf[0])) = 0 // wd=0 for overflow
		*(*uint32)(unsafe.Pointer(&overflowBuf[4])) = IN_Q_OVERFLOW
		*(*uint32)(unsafe.Pointer(&overflowBuf[8])) = 0  // cookie
		*(*uint32)(unsafe.Pointer(&overflowBuf[12])) = 0 // nameLen
		cosmo.RawSyscallDarwin(
			4,
			uintptr(inst.writeFD),
			uintptr(unsafe.Pointer(&overflowBuf[0])),
			uintptr(len(overflowBuf)),
			0, 0, 0,
		)
	}
}

// kqueueToInotify translates kqueue VNODE event flags to inotify mask.
func kqueueToInotify(kqFlags uint32, isDir bool) uint32 {
	var mask uint32

	if kqFlags&NOTE_DELETE != 0 {
		if isDir {
			mask |= IN_DELETE_SELF
		} else {
			mask |= IN_DELETE_SELF
		}
	}
	if kqFlags&NOTE_WRITE != 0 {
		if isDir {
			// Directory content changed - will be handled by snapshot diff.
			mask |= IN_MODIFY
		} else {
			mask |= IN_MODIFY
		}
	}
	if kqFlags&NOTE_EXTEND != 0 {
		mask |= IN_MODIFY
	}
	if kqFlags&NOTE_ATTRIB != 0 {
		mask |= IN_ATTRIB
	}
	if kqFlags&NOTE_RENAME != 0 {
		mask |= IN_MOVE_SELF
	}
	if kqFlags&NOTE_LINK != 0 {
		mask |= IN_ATTRIB
	}
	if kqFlags&NOTE_REVOKE != 0 {
		mask |= IN_DELETE_SELF
	}

	return mask
}

// dirSnapshot takes a snapshot of directory contents using getdents.
func dirSnapshot(dirPath string) map[string]fileSnap {
	dirFD, _, errno := cosmo.RawSyscallDarwin(
		darwinSYS_OPENAT,
		uintptr(^uint(1)), // AT_FDCWD = -2 as unsigned
		uintptr(unsafe.Pointer(strPtr(dirPath))),
		uintptr(0), // O_RDONLY
		0, 0, 0,
	)
	if int32(dirFD) < 0 {
		_ = errno
		return nil
	}
	defer cosmo.RawSyscallDarwin(darwinSYS_CLOSE, dirFD, 0, 0, 0, 0, 0)

	snap := make(map[string]fileSnap)
	buf := make([]byte, 4096)
	for {
		n, _, _ := cosmo.RawSyscallDarwin(
			darwinSYS_GETDIRENTRIES64,
			dirFD,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			0, 0, 0,
		)
		if n <= 0 {
			break
		}
		offset := 0
		for offset < int(n) {
			reclen := *(*uint16)(unsafe.Pointer(&buf[offset]))
			if reclen == 0 {
				break
			}
			ino := *(*uint64)(unsafe.Pointer(&buf[offset + 8]))
			_ = ino
			nameLen := *(*uint8)(unsafe.Pointer(&buf[offset + 16]))
			name := string(buf[offset+18 : offset+18+int(nameLen)])
			if name != "." && name != ".." {
				// Stat the entry to get mtime/size/mode.
				fullPath := dirPath + "/" + name
				var st Stat_t
				if err := Stat(fullPath, &st); err == nil {
					snap[name] = fileSnap{
						modTime: st.Mtim.Sec*1_000_000_000 + st.Mtim.Nsec,
						size:    st.Size,
						mode:    st.Mode,
						isDir:   st.Mode&S_IFDIR != 0,
					}
				}
			}
			offset += int(reclen)
		}
	}
	return snap
}

// strPtr returns a pointer to a null-terminated C string.
func strPtr(s string) *byte {
	b, _ := BytePtrFromString(s)
	return b
}

// basename returns the last component of a path.
func basename(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[i+1:]
		}
	}
	return path
}

// absPath resolves a path to an absolute path using getcwd.
func absPath(path string) string {
	if len(path) > 0 && path[0] == '/' {
		return path
	}
	// Get current working directory.
	buf := make([]byte, 4096)
	n, _, _ := Syscall(SYS_GETCWD, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	if n == 0 {
		return ""
	}
	cwd := string(buf[:n-1]) // remove trailing null
	if path == "." {
		return cwd
	}
	return cwd + "/" + path
}

// goString converts a C string pointer to a Go string.
func goString(p uintptr) string {
	if p == 0 {
		return ""
	}
	// Find length.
	n := 0
	for *(*byte)(unsafe.Pointer(p + uintptr(n))) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(unsafe.Pointer(p)), n))
}

// setNonblock sets the O_NONBLOCK flag on a file descriptor.
func setNonblock(fd int) {
	cosmo.RawSyscallDarwin(
		darwinSYS_FCNTL,
		uintptr(fd),
		uintptr(darwinF_SETFL),
		uintptr(darwinO_NONBLOCK),
		0, 0, 0,
	)
}

// setCloexec sets the FD_CLOEXEC flag on a file descriptor.
func setCloexec(fd int) {
	cosmo.RawSyscallDarwin(
		darwinSYS_FCNTL,
		uintptr(fd),
		2, // F_SETFD
		1, // FD_CLOEXEC
		0, 0, 0,
	)
}

func boolToUint32(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}
