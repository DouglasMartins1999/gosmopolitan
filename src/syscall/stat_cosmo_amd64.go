// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package syscall

import "unsafe"

func darwinErrnoResult(errno Errno) error {
	if errno == 0 {
		return nil
	}
	return errno
}

// Darwin struct stat layout (arm64) differs from Linux.
// The assembly wrappers (darwinStat, darwinFstat, darwinLstat, darwinFstatat)
// in asm_cosmo_arm64.s call the Darwin syscalls directly, bypassing the
// Linux→Darwin translation table.

// darwinStatT is the raw Darwin struct stat layout on arm64.
// Total size: 144 bytes.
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
// convertDarwinStat fills a Go Stat_t from a raw Darwin struct stat.
func convertDarwinStat(st *Stat_t, raw *darwinStatT) {
	st.Dev = uint64(raw.Dev)
	st.Ino = raw.Ino
	st.Nlink = uint64(raw.Nlink)
	st.Mode = uint32(raw.Mode)
	switch raw.Mode & 0xf000 {
	case 0x1000:
		st.Mode |= S_IFIFO
	case 0x2000:
		st.Mode |= S_IFCHR
	case 0x4000:
		st.Mode |= S_IFDIR
	case 0x6000:
		st.Mode |= S_IFBLK
	case 0x8000:
		st.Mode |= S_IFREG
	case 0xa000:
		st.Mode |= S_IFLNK
	case 0xc000:
		st.Mode |= S_IFSOCK
	}
	st.Uid = raw.Uid
	st.Gid = raw.Gid
	st.Rdev = uint64(raw.Rdev)
	st.Size = raw.Size
	st.Blksize = int64(raw.Blksize)
	st.Blocks = raw.Blocks
	st.Atim = raw.Atimespec
	st.Mtim = raw.Mtimespec
	st.Ctim = raw.Ctimespec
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

// darwinRawFstatToLinux writes a raw Linux arm64 struct stat directly to the
// caller's buffer, bypassing the intermediate Go Stat_t layout. This is used
// by RawSyscall6 when handling SYS_FSTAT for raw syscall consumers like
// modernc.org/libc that expect the Linux kernel stat layout.
//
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

// darwinRawFstatatToLinux writes a raw Linux arm64 struct stat directly to the
// caller's buffer. See darwinRawFstatToLinux for rationale.
//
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
	var raw darwinStatT
	if e := darwinFstatat(dirfd, path, (*byte)(unsafe.Pointer(&raw)), flags); e != 0 {
		return Errno(darwinErrnoToCosmo(Errno(e)))
	}
	convertDarwinStat(stat, &raw)
	return nil
}

func fstat(fd int, stat *Stat_t) (err error) {
	if CosmoDarwinHost() {
		return darwinErrnoResult(darwinRawFstat(fd, stat))
	}
	var raw darwinStatT
	if e := darwinFstat(fd, (*byte)(unsafe.Pointer(&raw))); e != 0 {
		return Errno(darwinErrnoToCosmo(Errno(e)))
	}
	convertDarwinStat(stat, &raw)
	return nil
}

func Stat(path string, stat *Stat_t) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if CosmoDarwinHost() {
		dirfd := _AT_FDCWD
		return darwinErrnoResult(darwinRawFstatat(dirfd, p, stat, 0))
	}
	var raw darwinStatT
	if e := darwinStat(p, (*byte)(unsafe.Pointer(&raw))); e != 0 {
		return Errno(darwinErrnoToCosmo(Errno(e)))
	}
	convertDarwinStat(stat, &raw)
	return nil
}

func Lstat(path string, stat *Stat_t) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if CosmoDarwinHost() {
		dirfd := _AT_FDCWD
		return darwinErrnoResult(darwinRawFstatat(dirfd, p, stat, _AT_SYMLINK_NOFOLLOW))
	}
	var raw darwinStatT
	if e := darwinLstat(p, (*byte)(unsafe.Pointer(&raw))); e != 0 {
		return Errno(darwinErrnoToCosmo(Errno(e)))
	}
	convertDarwinStat(stat, &raw)
	return nil
}
