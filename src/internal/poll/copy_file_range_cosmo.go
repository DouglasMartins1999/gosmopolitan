//go:build cosmo

package poll

import (
	"sync"
	"syscall"
)

// Cosmopolitan supports copy_file_range via its libc.
var supportCopyFileRange = sync.OnceValue(func() bool {
	return true
})

const maxCopyFileRangeRound = 0x7ffff000

func handleCopyFileRangeErr(err error, copied, written int64) (bool, error) {
	switch err {
	case syscall.ENOSYS:
		return false, nil
	case syscall.EXDEV, syscall.EINVAL, syscall.EIO, syscall.EOPNOTSUPP, syscall.EPERM:
		return false, nil
	case nil:
		if copied == 0 && written == 0 {
			return false, nil
		}
	}
	return true, err
}
