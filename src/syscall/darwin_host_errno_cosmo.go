// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

func darwinErrnoToCosmo(errno Errno) Errno {
	switch errno {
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
	}
	return errno
}
