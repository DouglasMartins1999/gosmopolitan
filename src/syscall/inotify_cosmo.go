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
	"sync/atomic"
	"unsafe"

	"internal/runtime/syscall/cosmo"
)

const inotifyMaxFD = 1024

// inotifyFDBitmap tracks which fds are inotify readFDs.
// Indexed by fd number, 1 = inotify fd. Used for nosplit-safe lookups.
var inotifyFDBitmap [inotifyMaxFD]atomic.Uint32

// inotifyFDInstances stores inotifyInstance pointers as unsafe.Pointer indexed by fd.
var inotifyFDInstances [inotifyMaxFD]unsafe.Pointer

// inotifyFDKqFDs stores kqueue fds indexed by readFD, for nosplit-safe access.
var inotifyFDKqFDs [inotifyMaxFD]atomic.Int32

// inotifyFDWriteFDs stores pipe write fds indexed by readFD, for nosplit-safe access.
var inotifyFDWriteFDs [inotifyMaxFD]atomic.Int32

// inotifyRegister adds an instance to the global registry.
// MUST be called from non-nosplit context (triggers write barrier).
func inotifyRegister(inst *inotifyInstance) {
	if inst.readFD < inotifyMaxFD {
		inotifyFDInstances[inst.readFD] = unsafe.Pointer(inst)
		inotifyFDKqFDs[inst.readFD].Store(int32(inst.kqFD))
		inotifyFDWriteFDs[inst.readFD].Store(int32(inst.writeFD))
		inotifyFDBitmap[inst.readFD].Store(1)
	}
}

// inotifyLookup finds an instance by its readFD.
//
//go:nosplit
func inotifyLookup(readFD int) *inotifyInstance {
	if readFD < 0 || readFD >= inotifyMaxFD {
		return nil
	}
	raw := atomic.LoadPointer(&inotifyFDInstances[readFD])
	if raw == nil {
		return nil
	}
	return (*inotifyInstance)(raw)
}

// inotifyUnregister removes an instance from the global registry.
func inotifyUnregister(readFD int) {
	if readFD >= 0 && readFD < inotifyMaxFD {
		inotifyFDBitmap[readFD].Store(0)
		inotifyFDKqFDs[readFD].Store(0)
		inotifyFDWriteFDs[readFD].Store(0)
		inotifyFDInstances[readFD] = nil
	}
}

func inotifyUnregisterIfMatch(inst *inotifyInstance) {
	readFD := inst.readFD
	if readFD < 0 || readFD >= inotifyMaxFD {
		return
	}
	if atomic.LoadPointer(&inotifyFDInstances[readFD]) != unsafe.Pointer(inst) {
		return
	}
	inotifyFDBitmap[readFD].Store(0)
	inotifyFDKqFDs[readFD].Store(0)
	inotifyFDWriteFDs[readFD].Store(0)
	inotifyFDInstances[readFD] = nil
}

// Darwin syscall numbers for kqueue/kevent.
const (
	darwinSYS_KQUEUE = 362
	darwinSYS_KEVENT = 363
	darwinSYS_CLOSE  = 6
	darwinF_GETFL    = 3
	darwinF_SETFL    = 4
	darwinO_EVTONLY  = 0x8000
)

// keventt is the Darwin kevent structure (arm64).
type keventt struct {
	Ident  uint64
	Filter int16
	Flags  uint16
	Fflags uint32
	Data   int64
	Udata  *byte
}

// fileSnap holds minimal info about a directory entry for snapshot comparison.
type fileSnap struct {
	modTime int64
	size    int64
	mode    uint32
	isDir   bool
}

// inotifyWatch represents a single path being watched.
type inotifyWatch struct {
	wd       uint32
	path     string
	fd       int
	isDir    bool
	mask     uint32
	prevSnap map[string]fileSnap
	prevFile *fileSnap
}

// inotifyInstance represents a single inotify file descriptor.
type inotifyInstance struct {
	readFD  int
	writeFD int
	kqFD    int

	mux         sync.Mutex
	writeMux    sync.Mutex
	cleanupOnce sync.Once
	closed      bool
	closedFlag  uint32 // atomic flag set by nosplit close handler
	watches     map[uint32]*inotifyWatch
	paths       map[string]uint32
	nextWd      uint32
	done        chan struct{}
	loopDone    chan struct{}
	pendingScan atomic.Uint32
}

// inotifyCloseCheck checks if fd is an emulated inotify readFD.
// This is nosplit-safe (uses atomic load on a fixed-size array).
//
//go:nosplit
func inotifyCloseCheck(fd int) bool {
	if fd < 0 || fd >= inotifyMaxFD {
		return false
	}
	return inotifyFDBitmap[fd].Load() != 0
}

// inotifyCloseFD performs minimal nosplit-safe teardown:
// 1. Mark closed in bitmap (atomic uint32, no write barrier)
// 2. Close kqFD (raw syscall, no allocation)
// 3. Return 0 to let normal close() proceed for readFD
//
// The kqFD closure causes the eventLoop to exit (kevent returns error).
// The eventLoop's cleanup() closes writeFD, causing EOF on the pipe.
// We DON'T close readFD here — the normal close() path handles it.
// The readFD stays open long enough for fsnotify's readEvents to get EOF.
//
//go:nosplit
func inotifyCloseFD(fd int) (uintptr, uintptr, Errno) {
	if fd < 0 || fd >= inotifyMaxFD || inotifyFDBitmap[fd].Load() == 0 {
		return 0, 0, 0
	}
	inotifyFDBitmap[fd].Store(0)
	if inst := inotifyLookup(fd); inst != nil {
		atomic.StoreUint32(&inst.closedFlag, 1)
	}
	writeFD := inotifyFDWriteFDs[fd].Load()
	if writeFD > 0 {
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(writeFD), 0, 0, 0, 0, 0)
	}
	kqFD := inotifyFDKqFDs[fd].Load()
	if kqFD > 0 {
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(kqFD), 0, 0, 0, 0, 0)
	}
	return 0, 0, 0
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
		return emulatedInotifyAddWatch(int(a1), unsafe.Pointer(a2), uint32(a3))
	case SYS_INOTIFY_RM_WATCH:
		return emulatedInotifyRmWatch(int(a1), uint32(a2))
	}
	return 0, 0, ENOSYS
}

// emulatedInotifyInit1 creates a new inotify instance.
// This is called from Syscall6 (non-nosplit context).
// emulatedInotifyInit1 creates a new inotify instance.
// This is called from handleInotifySyscall (nosplit context).
// Heap allocations are safe here because this function is NOT nosplit itself.
func emulatedInotifyInit1(flags int) (uintptr, uintptr, Errno) {
	var p [2]int
	if cosmoHostWindows() {
		var sp [2]int32
		errno, _ := cosmoHostSocketpair(AF_UNIX, SOCK_STREAM|SOCK_NONBLOCK, 0, &sp)
		if errno != 0 {
			return 0, 0, errno
		}
		p[0], p[1] = int(sp[0]), int(sp[1])
	} else {
		pipeFlags := 0
		if flags&IN_CLOEXEC != 0 {
			pipeFlags |= O_CLOEXEC
		}
		if err := Pipe2(p[:], pipeFlags); err != nil {
			if errno, ok := err.(Errno); ok {
				return 0, 0, errno
			}
			return 0, 0, EINVAL
		}
	}
	readFD := p[0]
	writeFD := p[1]

	kqFD := -1
	if !cosmoHostWindows() {
		setNonblock(writeFD)
		if flags&IN_NONBLOCK != 0 {
			setNonblock(readFD)
		}

		kqRet, _, kqErrno := cosmo.RawSyscallDarwin(darwinSYS_KQUEUE, 0, 0, 0, 0, 0, 0)
		if int32(kqRet) < 0 {
			cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(readFD), 0, 0, 0, 0, 0)
			cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(writeFD), 0, 0, 0, 0, 0)
			return 0, 0, Errno(kqErrno)
		}
		kqFD = int(kqRet)
		setNonblock(kqFD)

		if flags&IN_CLOEXEC != 0 {
			setCloexec(kqFD)
		}
	}

	inst := &inotifyInstance{
		readFD:   readFD,
		writeFD:  writeFD,
		kqFD:     kqFD,
		watches:  make(map[uint32]*inotifyWatch),
		paths:    make(map[string]uint32),
		nextWd:   1,
		done:     make(chan struct{}),
		loopDone: make(chan struct{}),
	}

	inotifyRegister(inst)
	inst.pendingScan.Store(1)
	go inst.eventLoop()

	return uintptr(readFD), 0, 0
}

// emulatedInotifyAddWatch adds a watch to an inotify instance.
// This is called from Syscall6 (non-nosplit context).
func emulatedInotifyAddWatch(fd int, pathname unsafe.Pointer, mask uint32) (uintptr, uintptr, Errno) {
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

	var st Stat_t
	if err := Stat(absPath, &st); err != nil {
		return 0, 0, EINVAL
	}
	isDir := st.Mode&S_IFDIR != 0

	inst.mux.Lock()

	// Check if already watching this path.
	if existingWd, ok := inst.paths[absPath]; ok {
		// Update mask for existing watch.
		inst.watches[existingWd].mask |= mask & IN_MASK_ADD
		if mask&IN_MASK_ADD == 0 {
			inst.watches[existingWd].mask = mask
		}
		inst.mux.Unlock()
		return uintptr(existingWd), 0, 0
	}

	wd := inst.nextWd
	inst.nextWd++

	w := &inotifyWatch{
		wd:    wd,
		path:  absPath,
		fd:    -1,
		isDir: isDir,
		mask:  mask,
	}
	inst.watches[wd] = w
	inst.paths[absPath] = wd

	inst.mux.Unlock()

	if isDir {
		w.prevSnap = dirSnapshot(absPath)
	} else {
		w.prevFile = statSnapshot(absPath)
	}
	inst.pendingScan.Store(1)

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

	if w.fd >= 0 {
		cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(w.fd), 0, 0, 0, 0, 0)
	}

	// Send IN_IGNORED event.
	inst.sendInotifyEvent(wd, IN_IGNORED, 0, "")

	return uintptr(0), 0, 0
}

// Close prepares an inotify instance for shutdown.
func (inst *inotifyInstance) Close() error {
	inst.mux.Lock()
	if inst.closed {
		inst.mux.Unlock()
		return nil
	}
	inst.closed = true
	inst.mux.Unlock()

	close(inst.done)
	<-inst.loopDone
	return nil
}

// eventLoop polls watched paths and translates detected changes to inotify
// events, writing them to the pipe.
func (inst *inotifyInstance) eventLoop() {
	defer close(inst.loopDone)

	for {
		// Check the done channel (from explicit Close).
		select {
		case <-inst.done:
			inst.cleanup()
			return
		default:
		}
		// Also check the closed flag (from nosplit SYS_CLOSE handler).
		inst.mux.Lock()
		loopClosed := inst.closed
		inst.mux.Unlock()
		if loopClosed {
			inst.cleanup()
			return
		}

		if atomic.LoadUint32(&inst.closedFlag) != 0 {
			inst.cleanup()
			return
		}

		if inst.pendingScan.Swap(0) != 0 {
			inst.pollWatches()
			// Run a short follow-up pass to coalesce bursts of changes that
			// occur before the reader drains the first batch.
			_ = inotifySleepNs(20_000_000)
			inst.pollWatches()
		}
		_ = inotifySleepNs(30_000_000)
		inst.pendingScan.Store(1)
	}
}

func (inst *inotifyInstance) pollWatches() {
	inst.mux.Lock()
	watches := make([]*inotifyWatch, 0, len(inst.watches))
	for _, w := range inst.watches {
		watches = append(watches, w)
	}
	inst.mux.Unlock()

	for _, w := range watches {
		if w.isDir {
			inst.handleDirSnapshotDiff(w)
			continue
		}
		inst.handleFileDiff(w)
	}
}

// cleanup releases all resources held by the inotify instance.
func (inst *inotifyInstance) cleanup() {
	inst.cleanupOnce.Do(func() {
		inst.mux.Lock()
		inst.closed = true
		inst.mux.Unlock()

		inotifyUnregisterIfMatch(inst)

		if atomic.LoadUint32(&inst.closedFlag) == 0 {
			inotifyCloseHostFD(inst.kqFD)
		}

		inst.mux.Lock()
		for _, w := range inst.watches {
			inotifyCloseHostFD(w.fd)
		}
		inst.watches = nil
		inst.paths = nil
		inst.mux.Unlock()

		if atomic.LoadUint32(&inst.closedFlag) == 0 {
			inotifyCloseHostFD(inst.writeFD)
		}
	})
}

// handleDirSnapshotDiff detects file-level changes in a watched directory
// by comparing the current snapshot with the previous one.
func (inst *inotifyInstance) handleDirSnapshotDiff(w *inotifyWatch) {
	currentSnap := dirSnapshot(w.path)

	inst.mux.Lock()
	prevSnap := w.prevSnap
	inst.mux.Unlock()

	if prevSnap == nil {
		inst.mux.Lock()
		w.prevSnap = currentSnap
		inst.mux.Unlock()
		return
	}

	// Snapshot polling can observe the middle of a burst of directory changes.
	// On Darwin/amd64 this showed up as missing the tail of a create storm
	// (for example file2.txt after file0/file1). Re-sample briefly before
	// emitting events so one read sees the whole burst, matching the behavior
	// fsnotify expects from inotify.
	currentSnap = stabilizeDirSnapshot(w.path, prevSnap, currentSnap)

	inst.mux.Lock()
	w.prevSnap = currentSnap
	inst.mux.Unlock()

	var batch []byte
	emit := func(mask uint32, name string) {
		if cosmoHostWindows() {
			batch = appendInotifyEvent(batch, w.wd, mask, 0, name)
			return
		}
		inst.sendInotifyEvent(w.wd, mask, 0, name)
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
			emit(inMask, name)
		} else {
			// File existed before - check for modifications.
			if curInfo.modTime != prevInfo.modTime || curInfo.size != prevInfo.size {
				emit(IN_MODIFY, name)
			}
			if curInfo.mode != prevInfo.mode {
				emit(IN_ATTRIB, name)
			}
		}
	}

	// Find deleted files.
	for name := range prevSnap {
		if _, exists := currentSnap[name]; !exists {
			emit(IN_DELETE, name)
		}
	}

	if len(batch) != 0 {
		inst.writeInotifyBytes(batch)
	}
}

func stabilizeDirSnapshot(path string, prevSnap map[string]fileSnap, currentSnap map[string]fileSnap) map[string]fileSnap {
	const settleSleepNs = 10_000_000
	const settleQuietPasses = 2
	const settleMaxPasses = 8

	quiet := 0
	for i := 0; i < settleMaxPasses; i++ {
		if dirSnapshotSettled(prevSnap, currentSnap) && dirSnapshotHasDelta(prevSnap, currentSnap) {
			quiet++
			if quiet >= settleQuietPasses {
				return currentSnap
			}
		} else {
			quiet = 0
		}

		_ = inotifySleepNs(settleSleepNs)
		next := dirSnapshot(path)
		if dirSnapshotsEqual(currentSnap, next) && dirSnapshotHasDelta(prevSnap, next) {
			quiet++
			if quiet >= settleQuietPasses {
				return next
			}
		} else {
			quiet = 0
		}
		currentSnap = next
	}
	return currentSnap
}

func dirSnapshotHasDelta(prevSnap map[string]fileSnap, currentSnap map[string]fileSnap) bool {
	if len(currentSnap) != len(prevSnap) {
		return true
	}
	for name, curInfo := range currentSnap {
		prevInfo, existed := prevSnap[name]
		if !existed || curInfo != prevInfo {
			return true
		}
	}
	return false
}

func dirSnapshotSettled(prevSnap map[string]fileSnap, currentSnap map[string]fileSnap) bool {
	if len(currentSnap) < len(prevSnap) {
		return false
	}
	for name, curInfo := range currentSnap {
		prevInfo, existed := prevSnap[name]
		if !existed {
			return false
		}
		if curInfo != prevInfo {
			return false
		}
	}
	return true
}

func dirSnapshotsEqual(a map[string]fileSnap, b map[string]fileSnap) bool {
	if len(a) != len(b) {
		return false
	}
	for name, av := range a {
		if bv, ok := b[name]; !ok || av != bv {
			return false
		}
	}
	return true
}

func (inst *inotifyInstance) handleFileDiff(w *inotifyWatch) {
	current := statSnapshot(w.path)

	inst.mux.Lock()
	prev := w.prevFile
	w.prevFile = current
	inst.mux.Unlock()

	if prev == nil {
		return
	}
	if current == nil {
		inst.sendInotifyEvent(w.wd, IN_DELETE_SELF, 0, "")
		inst.mux.Lock()
		delete(inst.watches, w.wd)
		delete(inst.paths, w.path)
		inst.mux.Unlock()
		return
	}
	if current.modTime != prev.modTime || current.size != prev.size {
		inst.sendInotifyEvent(w.wd, IN_MODIFY, 0, basename(w.path))
	}
	if current.mode != prev.mode {
		inst.sendInotifyEvent(w.wd, IN_ATTRIB, 0, basename(w.path))
	}
}

// sendInotifyEvent writes an inotify event to the pipe.
// The event framing matches the Linux inotify_event struct:
//   - wd (int32), mask (uint32), cookie (uint32), len (uint32)
//   - name[len] (null-terminated, padded to 16-byte alignment)
//
// The len field stores the allocated size of the name buffer (including null
// terminator and padding), NOT just the string length. This is critical for
// fsnotify's readEvents to correctly advance through multiple events.
func (inst *inotifyInstance) sendInotifyEvent(wd uint32, mask uint32, cookie uint32, name string) {
	inst.writeInotifyBytes(appendInotifyEvent(nil, wd, mask, cookie, name))
}

func appendInotifyEvent(dst []byte, wd uint32, mask uint32, cookie uint32, name string) []byte {
	nameBytes := []byte(name)
	rawNameLen := len(nameBytes)

	// Compute the padded name buffer length (what goes into the len field).
	var nameBufLen uint32
	if rawNameLen > 0 {
		// Include null terminator, then pad to SizeofInotifyEvent alignment.
		payloadLen := rawNameLen + 1
		if payloadLen%SizeofInotifyEvent != 0 {
			payloadLen += SizeofInotifyEvent - payloadLen%SizeofInotifyEvent
		}
		nameBufLen = uint32(payloadLen)
	}

	start := len(dst)
	totalLen := SizeofInotifyEvent + int(nameBufLen)
	dst = append(dst, make([]byte, totalLen)...)

	// Write inotify_event header.
	*(*int32)(unsafe.Pointer(&dst[start])) = int32(wd)
	*(*uint32)(unsafe.Pointer(&dst[start+4])) = mask
	*(*uint32)(unsafe.Pointer(&dst[start+8])) = cookie
	*(*uint32)(unsafe.Pointer(&dst[start+12])) = nameBufLen

	// Write name.
	if rawNameLen > 0 {
		copy(dst[start+SizeofInotifyEvent:], nameBytes)
		dst[start+SizeofInotifyEvent+rawNameLen] = 0 // null terminator
		// Remaining bytes are already zero from make().
	}
	return dst
}

func (inst *inotifyInstance) writeInotifyBytes(buf []byte) {
	inst.mux.Lock()
	closed := inst.closed
	inst.mux.Unlock()
	if closed {
		return
	}

	// Write to pipe with mutex to prevent interleaved writes from
	// concurrent sendInotifyEvent callers (eventLoop + RmWatch).
	inst.writeMux.Lock()
	_, errno := inotifyWriteHostFD(inst.writeFD, buf)
	inst.writeMux.Unlock()

	if errno != 0 {
		// Pipe full or error - send overflow event.
		overflowBuf := make([]byte, SizeofInotifyEvent)
		*(*int32)(unsafe.Pointer(&overflowBuf[0])) = 0 // wd=0 for overflow
		*(*uint32)(unsafe.Pointer(&overflowBuf[4])) = IN_Q_OVERFLOW
		*(*uint32)(unsafe.Pointer(&overflowBuf[8])) = 0  // cookie
		*(*uint32)(unsafe.Pointer(&overflowBuf[12])) = 0 // nameBufLen
		inst.writeMux.Lock()
		inotifyWriteHostFD(inst.writeFD, overflowBuf)
		inst.writeMux.Unlock()
	}
}

func inotifySleepNs(ns int64) Errno {
	if cosmoHostWindows() {
		return cosmoHostSleepNs(ns)
	}
	return darwinHostSleepNs(ns)
}

func inotifyWriteHostFD(fd int, buf []byte) (int, Errno) {
	if cosmoHostWindows() {
		if n, errno, ok := cosmoHostWriteSocket(fd, buf); ok {
			return n, errno
		}
		n, errno, ok := cosmoHostWriteFile(fd, buf)
		if ok {
			return n, errno
		}
		return 0, EBADF
	}
	r0, _, errno := cosmo.RawSyscallDarwin(
		4, // SYS_WRITE_DARWIN
		uintptr(fd),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		0, 0, 0,
	)
	return int(r0), Errno(errno)
}

func inotifyCloseHostFD(fd int) {
	if fd < 0 {
		return
	}
	if cosmoHostWindows() {
		cosmoHostClose(fd)
		return
	}
	cosmo.RawSyscallDarwin(darwinSYS_CLOSE, uintptr(fd), 0, 0, 0, 0, 0)
}

// kqueueToInotify translates kqueue VNODE event flags to inotify mask.
func kqueueToInotify(kqFlags uint32, isDir bool) uint32 {
	var mask uint32

	if kqFlags&NOTE_DELETE != 0 {
		mask |= IN_DELETE_SELF
	}
	if kqFlags&NOTE_WRITE != 0 {
		mask |= IN_MODIFY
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
	dirFD, err := Open(dirPath, O_RDONLY, 0)
	if err != nil {
		return nil
	}
	defer Close(dirFD)

	snap := make(map[string]fileSnap)
	buf := make([]byte, 4096)
	for {
		n, err := ReadDirent(dirFD, buf)
		if err != nil {
			break
		}
		if n <= 0 {
			break
		}

		_, _, names := ParseDirent(buf[:n], -1, nil)
		for _, name := range names {
			fullPath := dirPath + "/" + name
			if st := statSnapshot(fullPath); st != nil {
				snap[name] = fileSnap{
					modTime: st.modTime,
					size:    st.size,
					mode:    st.mode,
					isDir:   st.isDir,
				}
			}
		}
	}
	return snap
}

func statSnapshot(path string) *fileSnap {
	var st Stat_t
	if err := Stat(path, &st); err != nil {
		return nil
	}
	if cosmoHostWindows() && st.Mode&S_IFDIR == 0 {
		if fd, err := Open(path, O_RDONLY, 0); err == nil {
			var fst Stat_t
			if err := Fstat(fd, &fst); err == nil {
				st = fst
			}
			Close(fd)
		}
	}
	return &fileSnap{
		modTime: st.Mtim.Sec*1_000_000_000 + st.Mtim.Nsec,
		size:    st.Size,
		mode:    st.Mode,
		isDir:   st.Mode&S_IFDIR != 0,
	}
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
	buf := make([]byte, 4096)
	n, _, _ := Syscall(SYS_GETCWD, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	if n == 0 {
		return ""
	}
	cwd := string(buf[:n-1])
	if path == "." {
		return cwd
	}
	return cwd + "/" + path
}

// goString converts a C string pointer to a Go string.
func goString(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(p, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(p), n))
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
