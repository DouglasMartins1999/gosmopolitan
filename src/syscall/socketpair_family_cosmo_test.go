//go:build cosmo

package syscall_test

import "syscall"

func unixSocketpairFamily() int {
	return syscall.AF_UNIX
}
