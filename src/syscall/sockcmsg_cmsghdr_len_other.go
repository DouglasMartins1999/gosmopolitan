//go:build !cosmo

package syscall

func cmsghdrLen(l int) Cmsghdr {
	return Cmsghdr{Len: uint32(l)}
}
