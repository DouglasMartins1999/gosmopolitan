//go:build !cosmo

package os

func hostShouldSkipKqueueForRegularFile() bool {
	return false
}

func hostIsDarwinKqueue() bool {
	return false
}
