//go:build cosmo

package os

// Cosmopolitan does not use pidfd process handles.

func (ph *processHandle) closeHandle() {}
