// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

func darwinErrnoToCosmo(errno Errno) Errno {
	switch errno {
	case 1:
		return EPERM
	case 2:
		return ENOENT
	case 4:
		return EINTR
	case 5:
		return EIO
	case 9:
		return EBADF
	case 12:
		return ENOMEM
	case 13:
		return EACCES
	case 14:
		return EFAULT
	case 17:
		return EEXIST
	case 20:
		return ENOTDIR
	case 21:
		return EISDIR
	case 22:
		return EINVAL
	case 23:
		return ENFILE
	case 24:
		return EMFILE
	case 28:
		return ENOSPC
	case 30:
		return EROFS
	case 34:
		return ERANGE
	case 35:
		return EAGAIN
	case 36:
		return EINPROGRESS
	case 37:
		return EALREADY
	case 43:
		return EPROTONOSUPPORT
	case 45:
		return EOPNOTSUPP
	case 48:
		return EADDRINUSE
	case 49:
		return EADDRNOTAVAIL
	case 53:
		return ECONNABORTED
	case 54:
		return ECONNRESET
	case 56:
		return EISCONN
	case 57:
		return ENOTCONN
	case 60:
		return ETIMEDOUT
	case 61:
		return ECONNREFUSED
	case 62:
		return ELOOP
	case 63:
		return ENAMETOOLONG
	case 66:
		return ENOTEMPTY
	case 78:
		return ENOSYS
	}
	return errno
}
