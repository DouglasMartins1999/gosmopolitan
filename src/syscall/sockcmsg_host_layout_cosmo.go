//go:build cosmo

package syscall

func hostUsesDarwinCmsgLayout() bool {
	return CosmoDarwinHost()
}
