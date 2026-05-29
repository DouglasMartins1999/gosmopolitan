//go:build cosmo

package runtime

// Cosmopolitan has no cgroups. These are stubs.

func defaultGOMAXPROCSInit() {}

func defaultGOMAXPROCSUpdateGODEBUG() {}

func defaultGOMAXPROCS(ncpu int32) int32 {
	if ncpu <= 0 {
		ncpu = getCPUCount()
	}
	return ncpu
}
