//go:build !cosmo && unix

package syscall

func cmsghdrLen(l int) Cmsghdr {
	var h Cmsghdr
	h.SetLen(l)
	return h
}
