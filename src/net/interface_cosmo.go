// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package net

import (
	"internal/cosmo"
	"os"
	"syscall"
	"unsafe"
)

// If the ifindex is zero, interfaceTable returns mappings of all
// network interfaces. Otherwise it returns a mapping of a specific
// interface.
func interfaceTable(ifindex int) ([]Interface, error) {
	if cosmo.IsLinux() {
		return interfaceTableLinux(ifindex)
	}
	return interfaceTableGetifaddrs(ifindex)
}

// interfaceTableLinux uses netlink to enumerate interfaces (Linux only).
func interfaceTableLinux(ifindex int) ([]Interface, error) {
	tab, err := syscall.NetlinkRIB(syscall.RTM_GETLINK, syscall.AF_UNSPEC)
	if err != nil {
		return nil, os.NewSyscallError("netlinkrib", err)
	}
	msgs, err := syscall.ParseNetlinkMessage(tab)
	if err != nil {
		return nil, os.NewSyscallError("parsenetlinkmessage", err)
	}
	var ift []Interface
loop:
	for _, m := range msgs {
		switch m.Header.Type {
		case syscall.NLMSG_DONE:
			break loop
		case syscall.RTM_NEWLINK:
			ifim := (*syscall.IfInfomsg)(unsafe.Pointer(&m.Data[0]))
			if ifindex == 0 || ifindex == int(ifim.Index) {
				attrs, err := syscall.ParseNetlinkRouteAttr(&m)
				if err != nil {
					return nil, os.NewSyscallError("parsenetlinkrouteattr", err)
				}
				ift = append(ift, *newLink(ifim, attrs))
				if ifindex == int(ifim.Index) {
					break loop
				}
			}
		}
	}
	return ift, nil
}

// interfaceTableGetifaddrs uses getifaddrs to enumerate interfaces
// (macOS, FreeBSD, OpenBSD, NetBSD, Windows).
func interfaceTableGetifaddrs(ifindex int) ([]Interface, error) {
	ifap, err := cosmoGetifaddrsWrapper()
	if err != nil {
		return nil, os.NewSyscallError("getifaddrs", err)
	}
	defer cosmoFreeifaddrs(ifap)

	var ift []Interface
	seen := make(map[int]bool)

	for ifa := ifap; ifa != nil; ifa = ifa.Ifa_next {
		name := cStringToGo(ifa.Ifa_name)
		if name == "" {
			continue
		}

		// Get interface index from name.
		nameBytes, _ := syscall.BytePtrFromString(name)
		idx := int(cosmoIfNametoindex(nameBytes))
		if idx == 0 {
			continue
		}

		// Filter by index if requested.
		if ifindex != 0 && ifindex != idx {
			continue
		}

		// Skip duplicates (getifaddrs may return multiple entries per interface).
		if seen[idx] {
			continue
		}
		seen[idx] = true

		ifi := Interface{
			Index: idx,
			Name:  name,
			Flags: linkFlags(ifa.Ifa_flags),
		}

		// Extract hardware address from AF_LINK sockaddr if available.
		// On macOS/BSD, getifaddrs returns AF_LINK entries with sockaddr_dl.
		if ifa.Ifa_addr != nil {
			hwAddr := extractHardwareAddr(ifa.Ifa_addr)
			if hwAddr != nil {
				ifi.HardwareAddr = hwAddr
			}
		}

		ift = append(ift, ifi)
	}

	// Get MTU for each interface via ioctl.
	for i := range ift {
		ift[i].MTU = getMTU(ift[i].Name)
	}

	return ift, nil
}

// extractHardwareAddr extracts a hardware address from a sockaddr.
// Returns nil if the sockaddr is not AF_LINK or has no hardware address.
func extractHardwareAddr(sa *cosmoSockaddr) []byte {
	// AF_LINK = 0 on macOS/BSD (not available on Linux/Windows).
	// On Linux, getifaddrs doesn't return AF_LINK entries.
	// We check for non-zero sa_data that looks like a MAC address.
	if sa == nil {
		return nil
	}

	// Try to extract a 6-byte MAC address from sa_data.
	// This is a heuristic: if the first 6 bytes of sa_data are non-zero,
	// assume it's a hardware address.
	var hwAddr [6]byte
	copy(hwAddr[:], sa.Sa_data[:6])

	// Check if it looks like a valid MAC address (not all zeros).
	allZero := true
	for _, b := range hwAddr {
		if b != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		return nil
	}

	return hwAddr[:]
}

// getMTU gets the MTU of an interface via ioctl.
func getMTU(name string) int {
	// We need to call Cosmopolitan's C ioctl() (not raw syscall)
	// because SIOCGIFMTU is a runtime variable with platform-specific values.
	// cosmoIoctl calls the C ioctl() function which handles the translation.

	// Create a temporary socket for ioctl.
	// We use AF_INET SOCK_DGRAM which works on all platforms.
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return 0
	}
	defer syscall.Close(fd)

	// Build ifreq struct with interface name.
	var ifreq [40]byte // sizeof(struct ifreq) = 40 on amd64
	copy(ifreq[:16], name)
	ifreq[len(name)] = 0

	// Call ioctl(SIOCGIFMTU).
	// cosmoIoctl calls the C ioctl() which reads the runtime SIOCGIFMTU constant.
	r := cosmoIoctl(int32(fd), _SIOCGIFMTU, unsafe.Pointer(&ifreq[0]))
	if r < 0 {
		return 0
	}

	// MTU is at offset 16 in struct ifreq (after ifr_name[16]).
	return int(*(*uint32)(unsafe.Pointer(&ifreq[16])))
}

// _SIOCGIFMTU is the platform-specific SIOCGIFMTU constant.
// We read it from Cosmopolitan's runtime variable via linkname.
//
//go:linkname _cosmoSIOCGIFMTU SIOCGIFMTU
var _cosmoSIOCGIFMTU uint64

var _SIOCGIFMTU = _cosmoSIOCGIFMTU

// linkFlags converts raw interface flags to Go Flags.
func linkFlags(rawFlags uint32) Flags {
	var f Flags
	if rawFlags&syscall.IFF_UP != 0 {
		f |= FlagUp
	}
	if rawFlags&syscall.IFF_RUNNING != 0 {
		f |= FlagRunning
	}
	if rawFlags&syscall.IFF_BROADCAST != 0 {
		f |= FlagBroadcast
	}
	if rawFlags&syscall.IFF_LOOPBACK != 0 {
		f |= FlagLoopback
	}
	if rawFlags&syscall.IFF_POINTOPOINT != 0 {
		f |= FlagPointToPoint
	}
	if rawFlags&syscall.IFF_MULTICAST != 0 {
		f |= FlagMulticast
	}
	return f
}

// If the ifi is nil, interfaceAddrTable returns addresses for all
// network interfaces. Otherwise it returns addresses for a specific
// interface.
func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	if cosmo.IsLinux() {
		return interfaceAddrTableLinux(ifi)
	}
	return interfaceAddrTableGetifaddrs(ifi)
}

// interfaceAddrTableLinux uses netlink to enumerate addresses (Linux only).
func interfaceAddrTableLinux(ifi *Interface) ([]Addr, error) {
	tab, err := syscall.NetlinkRIB(syscall.RTM_GETADDR, syscall.AF_UNSPEC)
	if err != nil {
		return nil, os.NewSyscallError("netlinkrib", err)
	}
	msgs, err := syscall.ParseNetlinkMessage(tab)
	if err != nil {
		return nil, os.NewSyscallError("parsenetlinkmessage", err)
	}
	ifat, err := addrTable(ifi, msgs)
	if err != nil {
		return nil, err
	}
	return ifat, nil
}

func addrTable(ifi *Interface, msgs []syscall.NetlinkMessage) ([]Addr, error) {
	var ifat []Addr
loop:
	for _, m := range msgs {
		switch m.Header.Type {
		case syscall.NLMSG_DONE:
			break loop
		case syscall.RTM_NEWADDR:
			ifam := (*syscall.IfAddrmsg)(unsafe.Pointer(&m.Data[0]))
			if ifi == nil || ifi.Index == int(ifam.Index) {
				attrs, err := syscall.ParseNetlinkRouteAttr(&m)
				if err != nil {
					return nil, os.NewSyscallError("parsenetlinkrouteattr", err)
				}
				ifa := newAddr(ifam, attrs)
				if ifa != nil {
					ifat = append(ifat, ifa)
				}
			}
		}
	}
	return ifat, nil
}

func newAddr(ifam *syscall.IfAddrmsg, attrs []syscall.NetlinkRouteAttr) Addr {
	var ipPointToPoint bool
	for _, a := range attrs {
		if a.Attr.Type == syscall.IFA_LOCAL {
			ipPointToPoint = true
			break
		}
	}
	for _, a := range attrs {
		if ipPointToPoint && a.Attr.Type == syscall.IFA_ADDRESS {
			continue
		}
		switch ifam.Family {
		case syscall.AF_INET:
			return &IPNet{IP: IPv4(a.Value[0], a.Value[1], a.Value[2], a.Value[3]), Mask: CIDRMask(int(ifam.Prefixlen), 8*IPv4len)}
		case syscall.AF_INET6:
			ifa := &IPNet{IP: make(IP, IPv6len), Mask: CIDRMask(int(ifam.Prefixlen), 8*IPv6len)}
			copy(ifa.IP, a.Value[:])
			return ifa
		}
	}
	return nil
}

// interfaceAddrTableGetifaddrs uses getifaddrs to enumerate addresses
// (macOS, FreeBSD, OpenBSD, NetBSD, Windows).
func interfaceAddrTableGetifaddrs(ifi *Interface) ([]Addr, error) {
	ifap, err := cosmoGetifaddrsWrapper()
	if err != nil {
		return nil, os.NewSyscallError("getifaddrs", err)
	}
	defer cosmoFreeifaddrs(ifap)

	var ifat []Addr
	for ifa := ifap; ifa != nil; ifa = ifa.Ifa_next {
		name := cStringToGo(ifa.Ifa_name)
		if name == "" {
			continue
		}

		// Filter by interface if specified.
		if ifi != nil && ifi.Name != name {
			continue
		}

		// Extract IP address from sockaddr.
		ip := cosmoSockaddrToIP(ifa.Ifa_addr)
		if ip == nil {
			continue
		}

		// Extract netmask.
		mask := cosmoSockaddrToIPMask(ifa.Ifa_netmask)
		if mask == nil {
			// Default mask if not available.
			if len(ip) == IPv4len {
				mask = CIDRMask(32, 32)
			} else {
				mask = CIDRMask(128, 128)
			}
		}

		ifat = append(ifat, &IPNet{IP: ip, Mask: mask})
	}
	return ifat, nil
}

// cosmoSockaddrToIP converts a cosmoSockaddr to an IP address.
func cosmoSockaddrToIP(sa *cosmoSockaddr) IP {
	if sa == nil {
		return nil
	}
	switch sa.Sa_family {
	case syscall.AF_INET:
		sin := (*cosmoSockaddrIn)(unsafe.Pointer(sa))
		return IPv4(sin.Sin_addr[0], sin.Sin_addr[1], sin.Sin_addr[2], sin.Sin_addr[3])
	case syscall.AF_INET6:
		sin6 := (*cosmoSockaddrIn6)(unsafe.Pointer(sa))
		ip := make(IP, IPv6len)
		copy(ip, sin6.Sin6_addr[:])
		return ip
	}
	return nil
}

// cosmoSockaddrToIPMask converts a cosmoSockaddr to an IP mask.
func cosmoSockaddrToIPMask(sa *cosmoSockaddr) IPMask {
	if sa == nil {
		return nil
	}
	switch sa.Sa_family {
	case syscall.AF_INET:
		sin := (*cosmoSockaddrIn)(unsafe.Pointer(sa))
		return IPv4Mask(sin.Sin_addr[0], sin.Sin_addr[1], sin.Sin_addr[2], sin.Sin_addr[3])
	case syscall.AF_INET6:
		sin6 := (*cosmoSockaddrIn6)(unsafe.Pointer(sa))
		mask := make(IPMask, IPv6len)
		copy(mask, sin6.Sin6_addr[:])
		return mask
	}
	return nil
}

const (
	// See linux/if_arp.h.
	sysARPHardwareIPv4IPv4 = 768 // IPv4 over IPv4 tunneling
	sysARPHardwareIPv6IPv6 = 769 // IPv6 over IPv6 tunneling
	sysARPHardwareIPv6IPv4 = 776 // IPv6 over IPv4 tunneling
	sysARPHardwareGREIPv4  = 778 // any over GRE over IPv4 tunneling
	sysARPHardwareGREIPv6  = 823 // any over GRE over IPv6 tunneling
)

// newLink creates an Interface from netlink data (Linux only).
func newLink(ifim *syscall.IfInfomsg, attrs []syscall.NetlinkRouteAttr) *Interface {
	ifi := &Interface{Index: int(ifim.Index), Flags: linkFlags(ifim.Flags)}
	for _, a := range attrs {
		switch a.Attr.Type {
		case syscall.IFLA_ADDRESS:
			switch len(a.Value) {
			case IPv4len:
				switch ifim.Type {
				case sysARPHardwareIPv4IPv4, sysARPHardwareGREIPv4, sysARPHardwareIPv6IPv4:
					continue
				}
			case IPv6len:
				switch ifim.Type {
				case sysARPHardwareIPv6IPv6, sysARPHardwareGREIPv6:
					continue
				}
			}
			var nonzero bool
			for _, b := range a.Value {
				if b != 0 {
					nonzero = true
					break
				}
			}
			if nonzero {
				ifi.HardwareAddr = a.Value[:]
			}
		case syscall.IFLA_IFNAME:
			ifi.Name = string(a.Value[:len(a.Value)-1])
		case syscall.IFLA_MTU:
			ifi.MTU = int(*(*uint32)(unsafe.Pointer(&a.Value[:4][0])))
		}
	}
	return ifi
}

// interfaceMulticastAddrTable returns multicast addresses for a
// specific interface.
func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	if cosmo.IsLinux() {
		return interfaceMulticastAddrTableLinux(ifi)
	}
	// On non-Linux platforms, multicast address enumeration is not
	// available without platform-specific APIs (route sockets on macOS,
	// GetAdaptersAddresses on Windows). Return empty, matching the
	// behavior of Go's interface_bsdvar.go for OpenBSD/NetBSD/DragonFly.
	return nil, nil
}

// interfaceMulticastAddrTableLinux reads /proc/net/igmp and /proc/net/igmp6.
func interfaceMulticastAddrTableLinux(ifi *Interface) ([]Addr, error) {
	ifmat4 := parseProcNetIGMP("/proc/net/igmp", ifi)
	ifmat6 := parseProcNetIGMP6("/proc/net/igmp6", ifi)
	return append(ifmat4, ifmat6...), nil
}

func parseProcNetIGMP(path string, ifi *Interface) []Addr {
	fd, err := open(path)
	if err != nil {
		return nil
	}
	defer fd.close()
	var (
		ifmat []Addr
		name  string
	)
	fd.readLine() // skip first line
	b := make([]byte, IPv4len)
	for l, ok := fd.readLine(); ok; l, ok = fd.readLine() {
		f := splitAtBytes(l, " :\r\t\n")
		if len(f) < 4 {
			continue
		}
		switch {
		case l[0] != ' ' && l[0] != '\t': // new interface line
			name = f[1]
		case len(f[0]) == 8:
			if ifi == nil || name == ifi.Name {
				for i := 0; i+1 < len(f[0]); i += 2 {
					b[i/2], _ = xtoi2(f[0][i:i+2], 0)
				}
				i := *(*uint32)(unsafe.Pointer(&b[:4][0]))
				ifma := &IPAddr{IP: IPv4(byte(i>>24), byte(i>>16), byte(i>>8), byte(i))}
				ifmat = append(ifmat, ifma)
			}
		}
	}
	return ifmat
}

func parseProcNetIGMP6(path string, ifi *Interface) []Addr {
	fd, err := open(path)
	if err != nil {
		return nil
	}
	defer fd.close()
	var ifmat []Addr
	b := make([]byte, IPv6len)
	for l, ok := fd.readLine(); ok; l, ok = fd.readLine() {
		f := splitAtBytes(l, " \r\t\n")
		if len(f) < 6 {
			continue
		}
		if ifi == nil || f[1] == ifi.Name {
			for i := 0; i+1 < len(f[2]); i += 2 {
				b[i/2], _ = xtoi2(f[2][i:i+2], 0)
			}
			ifma := &IPAddr{IP: IP{b[0], b[1], b[2], b[3], b[4], b[5], b[6], b[7], b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15]}}
			ifmat = append(ifmat, ifma)
		}
	}
	return ifmat
}
