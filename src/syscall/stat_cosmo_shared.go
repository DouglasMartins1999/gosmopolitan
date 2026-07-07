// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && (amd64 || arm64)

package syscall

import "unsafe"

func darwinErrnoResult(errno Errno) error {
	if errno == 0 {
		return nil
	}
	return errno
}

// Darwin struct stat layout differs from Linux.
type darwinStatT struct {
	Dev       int32    // offset 0
	Mode      uint16   // offset 4
	Nlink     uint16   // offset 6
	Ino       uint64   // offset 8
	Uid       uint32   // offset 16
	Gid       uint32   // offset 20
	Rdev      int32    // offset 24
	Pad0      [4]byte  // offset 28
	Atimespec Timespec // offset 32
	Mtimespec Timespec // offset 48
	Ctimespec Timespec // offset 64
	Birthtime Timespec // offset 80
	Size      int64    // offset 96
	Blocks    int64    // offset 104
	Blksize   int32    // offset 112
	Flags     uint32   // offset 116
	Gen       uint32   // offset 120
	Lspare    int32    // offset 124
	Qspare    [2]int64 // offset 128
}

//go:noescape
func darwinStat(path *byte, buf *byte) int32

//go:noescape
func darwinFstat(fd int, buf *byte) int32

//go:noescape
func darwinLstat(path *byte, buf *byte) int32

//go:noescape
func darwinFstatat(dirfd int, path *byte, buf *byte, flags int) int32

//go:nosplit
func convertDarwinStat(st *Stat_t, raw *darwinStatT) {
	st.Dev = uint64(raw.Dev)
	st.Ino = raw.Ino
	statSetNlink(st, raw.Nlink)
	st.Mode = uint32(raw.Mode)
	st.Uid = raw.Uid
	st.Gid = raw.Gid
	st.Rdev = uint64(raw.Rdev)
	st.Size = raw.Size
	statSetBlksize(st, raw.Blksize)
	st.Blocks = raw.Blocks
	st.Atim = raw.Atimespec
	st.Mtim = raw.Mtimespec
	st.Ctim = raw.Ctimespec
}

func statSetNlink(st *Stat_t, n uint16) {
	ptr := unsafe.Pointer(uintptr(unsafe.Pointer(st)) + unsafe.Offsetof(st.Nlink))
	switch unsafe.Sizeof(st.Nlink) {
	case 4:
		*(*uint32)(ptr) = uint32(n)
	case 8:
		*(*uint64)(ptr) = uint64(n)
	default:
		panic("unexpected Stat_t.Nlink size")
	}
}

func statSetBlksize(st *Stat_t, n int32) {
	ptr := unsafe.Pointer(uintptr(unsafe.Pointer(st)) + unsafe.Offsetof(st.Blksize))
	switch unsafe.Sizeof(st.Blksize) {
	case 4:
		*(*int32)(ptr) = n
	case 8:
		*(*int64)(ptr) = int64(n)
	default:
		panic("unexpected Stat_t.Blksize size")
	}
}

//go:nosplit
func darwinRawFstatat(dirfd int, path *byte, stat *Stat_t, flags int) Errno {
	dirfd = darwinAtDirfd(dirfd)
	switch flags {
	case 0:
	case _AT_SYMLINK_NOFOLLOW:
		flags = darwinAT_SYMLINK_NOFOLLOW
	default:
		return EINVAL
	}
	var raw darwinStatT
	if e := darwinFstatat(dirfd, path, (*byte)(unsafe.Pointer(&raw)), flags); e != 0 {
		return Errno(darwinErrnoToCosmo(Errno(e)))
	}
	convertDarwinStat(stat, &raw)
	return 0
}

//go:nosplit
func darwinRawFstat(fd int, stat *Stat_t) Errno {
	var raw darwinStatT
	if e := darwinFstat(fd, (*byte)(unsafe.Pointer(&raw))); e != 0 {
		return Errno(darwinErrnoToCosmo(Errno(e)))
	}
	convertDarwinStat(stat, &raw)
	return 0
}

//go:nosplit
func darwinRawFstatToLinux(fd int, out *linuxStatT) Errno {
	var raw darwinStatT
	if e := darwinFstat(fd, (*byte)(unsafe.Pointer(&raw))); e != 0 {
		return Errno(darwinErrnoToCosmo(Errno(e)))
	}
	out.Dev = uint64(raw.Dev)
	out.Ino = raw.Ino
	out.Mode = uint32(raw.Mode)
	out.Nlink = uint32(raw.Nlink)
	out.Uid = raw.Uid
	out.Gid = raw.Gid
	out.Rdev = uint64(raw.Rdev)
	out.Pad1 = 0
	out.Size = raw.Size
	out.Blksize = int32(raw.Blksize)
	out.Pad2 = 0
	out.Blocks = raw.Blocks
	out.Atim = raw.Atimespec
	out.Mtim = raw.Mtimespec
	out.Ctim = raw.Ctimespec
	return 0
}

//go:nosplit
func darwinRawFstatatToLinux(dirfd int, path *byte, out *linuxStatT, flags int) Errno {
	dirfd = darwinAtDirfd(dirfd)
	switch flags {
	case 0:
	case _AT_SYMLINK_NOFOLLOW:
		flags = darwinAT_SYMLINK_NOFOLLOW
	default:
		return EINVAL
	}
	var raw darwinStatT
	if e := darwinFstatat(dirfd, path, (*byte)(unsafe.Pointer(&raw)), flags); e != 0 {
		return Errno(darwinErrnoToCosmo(Errno(e)))
	}
	out.Dev = uint64(raw.Dev)
	out.Ino = raw.Ino
	out.Mode = uint32(raw.Mode)
	out.Nlink = uint32(raw.Nlink)
	out.Uid = raw.Uid
	out.Gid = raw.Gid
	out.Rdev = uint64(raw.Rdev)
	out.Pad1 = 0
	out.Size = raw.Size
	out.Blksize = int32(raw.Blksize)
	out.Pad2 = 0
	out.Blocks = raw.Blocks
	out.Atim = raw.Atimespec
	out.Mtim = raw.Mtimespec
	out.Ctim = raw.Ctimespec
	return 0
}

func fstatat(dirfd int, path *byte, stat *Stat_t, flags int) (err error) {
	if CosmoDarwinHost() {
		return darwinErrnoResult(darwinRawFstatat(dirfd, path, stat, flags))
	}
	_, _, e1 := Syscall6(SYS_NEWFSTATAT, uintptr(dirfd), uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(stat)), uintptr(flags), 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func fstat(fd int, stat *Stat_t) (err error) {
	if CosmoDarwinHost() {
		return darwinErrnoResult(darwinRawFstat(fd, stat))
	}
	_, _, e1 := Syscall(SYS_FSTAT, uintptr(fd), uintptr(unsafe.Pointer(stat)), 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func Stat(path string, stat *Stat_t) (err error) {
	if errno, ok := cosmoHostStat(path, stat); ok {
		return darwinErrnoResult(errno)
	}
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if CosmoDarwinHost() {
		return darwinErrnoResult(darwinRawFstatat(_AT_FDCWD, p, stat, 0))
	}
	return fstatat(_AT_FDCWD, p, stat, 0)
}

func Lstat(path string, stat *Stat_t) (err error) {
	if errno, ok := cosmoHostStat(path, stat); ok {
		return darwinErrnoResult(errno)
	}
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if CosmoDarwinHost() {
		return darwinErrnoResult(darwinRawFstatat(_AT_FDCWD, p, stat, _AT_SYMLINK_NOFOLLOW))
	}
	return fstatat(_AT_FDCWD, p, stat, _AT_SYMLINK_NOFOLLOW)
}
