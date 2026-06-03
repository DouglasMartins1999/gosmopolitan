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
	return interfaceTableBSD(ifindex)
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

// interfaceTableBSD returns interfaces on Darwin/BSD.
// SIOCGIFCONF and getifaddrs (via dlsym) both fail on APE binaries,
// so we return a minimal loopback interface. This is sufficient for
// most programs that need net.Interfaces() for local address detection.
func interfaceTableBSD(ifindex int) ([]Interface, error) {
	if ifindex != 0 && ifindex != 1 {
		return nil, nil
	}
	return []Interface{{
		Index: 1,
		Name:  "lo0",
		Flags: FlagUp | FlagLoopback | FlagMulticast,
		MTU:   16384,
	}}, nil
}

// cStringToGo converts a C string to a Go string.
func cStringToGo(ptr *byte) string {
	if ptr == nil {
		return ""
	}
	var b []byte
	for p := ptr; *p != 0; p = (*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + 1)) {
		b = append(b, *p)
	}
	return string(b)
}

// bsdSockaddr mirrors struct sockaddr for basic family extraction.
type bsdSockaddr struct {
	Len    uint8
	Family uint8
}

// interfaceTableIOCTL uses ioctl(SIOCGIFCONF) to enumerate interfaces.
// This is how Cosmopolitan's getifaddrs works internally.
// Works on macOS, FreeBSD, OpenBSD, NetBSD, and Windows (via Cosmopolitan).
func interfaceTableIOCTL(ifindex int) ([]Interface, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return nil, os.NewSyscallError("socket", err)
	}
	defer syscall.Close(fd)

	// First call to SIOCGIFCONF to get the required buffer size.
	var ifconf struct {
		IfcLen  int32
		_pad    [4]byte
		IfcBuf  unsafe.Pointer
	}
	_, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, uintptr(fd), _SIOCGIFCONF, uintptr(unsafe.Pointer(&ifconf)), 0, 0, 0)
	if errno != 0 {
		return nil, os.NewSyscallError("ioctl(SIOCGIFCONF-size)", errno)
	}

	// Allocate buffer and call again.
	bufSize := ifconf.IfcLen
	if bufSize < 1024 {
		bufSize = 4096
	}
	buf := make([]byte, bufSize)
	ifconf.IfcBuf = unsafe.Pointer(&buf[0])
	ifconf.IfcLen = bufSize

	_, _, errno = syscall.Syscall6(syscall.SYS_IOCTL, uintptr(fd), _SIOCGIFCONF, uintptr(unsafe.Pointer(&ifconf)), 0, 0, 0)
	if errno != 0 {
		return nil, os.NewSyscallError("ioctl(SIOCGIFCONF)", errno)
	}

	// Parse ifreq entries from the buffer.
	// struct ifreq is 40 bytes on amd64/arm64:
	//   offset 0-15: ifr_name[16]
	//   offset 16-39: union (sockaddr, flags, etc.)
	const ifreqSize = 40
	var ift []Interface
	seen := make(map[string]int) // name -> index

	for off := 0; off+ifreqSize <= int(ifconf.IfcLen); off += ifreqSize {
		ifr := buf[off : off+ifreqSize]

		// Extract interface name (null-terminated, up to 16 bytes).
		name := cBytesToGo(ifr[:16])
		if name == "" {
			continue
		}

		// Get or create interface entry.
		idx, exists := seen[name]
		if !exists {
			// Get interface index via ioctl(SIOCGIFINDEX).
			idx = getIfIndex(fd, name)
			if idx == 0 {
				continue
			}
			seen[name] = idx

			// Get interface flags.
			flags := getIfFlags(fd, name)

			ifi := Interface{
				Index: idx,
				Name:  name,
				Flags: linkFlags(flags),
				MTU:   getMTU(fd, name),
			}

			// Get hardware address.
			hwAddr := getIfHWAddr(fd, name)
			if hwAddr != nil {
				ifi.HardwareAddr = hwAddr
			}

			if ifindex == 0 || ifindex == idx {
				ift = append(ift, ifi)
			}
		}
	}

	// Also read IPv6 addresses from /proc/net/if_inet6.
	readProcNetIfInet6(&ift, ifindex)

	return ift, nil
}

// getIfIndex gets the interface index via ioctl(SIOCGIFINDEX).
func getIfIndex(fd int, name string) int {
	var ifreq [40]byte
	copy(ifreq[:16], name)
	r := ioctl(fd, _SIOCGIFINDEX, unsafe.Pointer(&ifreq[0]))
	if r < 0 {
		return 0
	}
	return int(*(*int32)(unsafe.Pointer(&ifreq[16])))
}

// getIfFlags gets interface flags via ioctl(SIOCGIFFLAGS).
func getIfFlags(fd int, name string) uint32 {
	var ifreq [40]byte
	copy(ifreq[:16], name)
	r := ioctl(fd, _SIOCGIFFLAGS, unsafe.Pointer(&ifreq[0]))
	if r < 0 {
		return 0
	}
	return uint32(*(*uint16)(unsafe.Pointer(&ifreq[16])))
}

// getIfHWAddr gets the hardware address via ioctl(SIOCGIFHWADDR).
// On Darwin/BSD where SIOCGIFHWADDR does not exist, falls back to
// getifaddrs() to read the MAC from AF_LINK sockaddr_dl.
func getIfHWAddr(fd int, name string) []byte {
	if _SIOCGIFHWADDR != 0 {
		var ifreq [40]byte
		copy(ifreq[:16], name)
		r := ioctl(fd, _SIOCGIFHWADDR, unsafe.Pointer(&ifreq[0]))
		if r >= 0 {
			// Hardware address is at offset 18 (sa_family at 16, sa_data at 18).
			hwAddr := make([]byte, 6)
			copy(hwAddr, ifreq[18:24])
			if !isAllZero(hwAddr) {
				return hwAddr
			}
		}
		return nil
	}
	// SIOCGIFHWADDR not available (Darwin/BSD). Use getifaddrs().
	return getIfHWAddrBSD(name)
}

func isAllZero(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

// getIfHWAddrBSD uses getifaddrs() to retrieve the MAC address on BSD hosts.
// It walks the ifaddrs linked list, matches by interface name, and extracts
// the hardware address from sockaddr_dl (AF_LINK) structures.
func getIfHWAddrBSD(name string) []byte {
	getifaddrsFn := _netCosmoDarwinGetifaddrs()
	freeifaddrsFn := _netCosmoDarwinFreeifaddrs()
	if getifaddrsFn == 0 || freeifaddrsFn == 0 {
		return nil
	}

	var ifap *bsdIfaddrs
	ret := _syscallCosmoDarwinCall2(getifaddrsFn, uintptr(unsafe.Pointer(&ifap)), 0)
	if int32(ret) != 0 || ifap == nil {
		return nil
	}
	defer _syscallCosmoDarwinCall2(freeifaddrsFn, uintptr(unsafe.Pointer(ifap)), 0)

	for ifa := ifap; ifa != nil; ifa = ifa.Next {
		if ifa.Addr == nil {
			continue
		}
		// Match interface name.
		if ifa.Name == nil {
			continue
		}
		if !cStringEqual(ifa.Name, name) {
			continue
		}
		// Check if this is an AF_LINK address.
		sa := (*bsdSockaddrDatalink)(ifa.Addr)
		if sa.Family != _AF_LINK {
			continue
		}
		// MAC address is in the sdl_data field at offset sdl_nlen.
		if sa.Alen == 0 || int(sa.Nlen)+int(sa.Alen) > len(sa.Data) {
			continue
		}
		hwAddr := make([]byte, sa.Alen)
		copy(hwAddr, sa.Data[sa.Nlen:sa.Nlen+sa.Alen])
		if !isAllZero(hwAddr) {
			return hwAddr
		}
	}
	return nil
}

// cStringEqual checks if a C string at ptr equals the Go string s.
func cStringEqual(ptr *byte, s string) bool {
	for i := 0; i < len(s); i++ {
		if *(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(ptr)) + uintptr(i))) != s[i] {
			return false
		}
	}
	// Check null terminator.
	if *(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(ptr)) + uintptr(len(s)))) != 0 {
		return false
	}
	return true
}

// BSD structures for getifaddrs on Darwin/BSD hosts.

//go:linkname _netCosmoDarwinGetifaddrs runtime.net_cosmoDarwinGetifaddrs
func _netCosmoDarwinGetifaddrs() uintptr

//go:linkname _netCosmoDarwinFreeifaddrs runtime.net_cosmoDarwinFreeifaddrs
func _netCosmoDarwinFreeifaddrs() uintptr

//go:linkname _syscallCosmoDarwinCall2 syscall.cosmoDarwinCall2
func _syscallCosmoDarwinCall2(fn, a1, a2 uintptr) uintptr

// bsdIfaddrs mirrors struct ifaddrs from <ifaddrs.h>.
type bsdIfaddrs struct {
	Next     *bsdIfaddrs
	Name     *byte
	Flags    uint32
	_        [4]byte // padding
	Addr     unsafe.Pointer
	Netmask  unsafe.Pointer
	Dstaddr  unsafe.Pointer
	Data     unsafe.Pointer
}

// bsdSockaddrDatalink mirrors struct sockaddr_dl from <net/if_dl.h>.
type bsdSockaddrDatalink struct {
	Len    uint8
	Family uint8
	Index  uint16
	Type   uint8
	Nlen   uint8
	Alen   uint8
	Slen   uint8
	Data   [12]byte
}

const _AF_LINK = 0x12

// getMTU gets the MTU of an interface via ioctl(SIOCGIFMTU).
func getMTU(fd int, name string) int {
	var ifreq [40]byte
	copy(ifreq[:16], name)
	r := ioctl(fd, _SIOCGIFMTU, unsafe.Pointer(&ifreq[0]))
	if r < 0 {
		return 0
	}
	return int(*(*uint32)(unsafe.Pointer(&ifreq[16])))
}

// ioctl performs a raw ioctl syscall.
func ioctl(fd int, req uintptr, arg unsafe.Pointer) int32 {
	r, _, _ := syscall.Syscall6(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(arg), 0, 0, 0)
	return int32(r)
}

// cBytesToGo converts a null-terminated byte slice to a Go string.
func cBytesToGo(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

// readProcNetIfInet6 reads /proc/net/if_inet6 for IPv6 addresses.
func readProcNetIfInet6(ift *[]Interface, ifindex int) {
	fd, err := open("/proc/net/if_inet6")
	if err != nil {
		return
	}
	defer fd.close()

	for l, ok := fd.readLine(); ok; l, ok = fd.readLine() {
		// Format: address if_number prefixlen scope flags interface_name
		// Example: 00000000000000000000000000000001 01 80 10 80 lo
		f := splitAtBytes(l, " \r\t\n")
		if len(f) < 6 {
			continue
		}

		idx := 0
		for i := 0; i+1 < len(f[1]); i += 2 {
			b, _ := xtoi2(f[1][i:i+2], 0)
			idx = idx*256 + int(b)
		}
		if ifindex != 0 && ifindex != idx {
			continue
		}

		name := f[5]

		// Parse 32-char hex IPv6 address.
		var ip [16]byte
		for i := 0; i+1 < len(f[0]); i += 2 {
			b, _ := xtoi2(f[0][i:i+2], 0)
			ip[i/2] = b
		}

		// Find or create interface entry.
		found := false
		for i := range *ift {
			if (*ift)[i].Index == idx {
				found = true
				break
			}
		}
		if !found {
			*ift = append(*ift, Interface{
				Index: idx,
				Name:  name,
			})
		}
	}
}

// Ioctl constants accessed via linkname from Cosmopolitan's runtime variables.
//
//go:linkname _cosmoSIOCGIFCONF SIOCGIFCONF
var _cosmoSIOCGIFCONF uint64

//go:linkname _cosmoSIOCGIFFLAGS SIOCGIFFLAGS
var _cosmoSIOCGIFFLAGS uint64

//go:linkname _cosmoSIOCGIFADDR SIOCGIFADDR
var _cosmoSIOCGIFADDR uint64

//go:linkname _cosmoSIOCGIFNETMASK SIOCGIFNETMASK
var _cosmoSIOCGIFNETMASK uint64

//go:linkname _cosmoSIOCGIFINDEX SIOCGIFINDEX
var _cosmoSIOCGIFINDEX uint64

//go:linkname _cosmoSIOCGIFBRDADDR SIOCGIFBRDADDR
var _cosmoSIOCGIFBRDADDR uint64

//go:linkname _cosmoSIOCGIFDSTADDR SIOCGIFDSTADDR
var _cosmoSIOCGIFDSTADDR uint64

//go:linkname _cosmoSIOCGIFHWADDR SIOCGIFHWADDR
var _cosmoSIOCGIFHWADDR uint64

//go:linkname _cosmoSIOCGIFMTU SIOCGIFMTU
var _cosmoSIOCGIFMTU uint64

var (
	_SIOCGIFCONF    = uintptr(_cosmoSIOCGIFCONF)
	_SIOCGIFFLAGS   = uintptr(_cosmoSIOCGIFFLAGS)
	_SIOCGIFADDR    = uintptr(_cosmoSIOCGIFADDR)
	_SIOCGIFNETMASK = uintptr(_cosmoSIOCGIFNETMASK)
	_SIOCGIFINDEX   = uintptr(_cosmoSIOCGIFINDEX)
	_SIOCGIFBRDADDR = uintptr(_cosmoSIOCGIFBRDADDR)
	_SIOCGIFDSTADDR = uintptr(_cosmoSIOCGIFDSTADDR)
	_SIOCGIFHWADDR  = uintptr(_cosmoSIOCGIFHWADDR)
	_SIOCGIFMTU     = uintptr(_cosmoSIOCGIFMTU)
)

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
	return interfaceAddrTableBSD(ifi)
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

// interfaceAddrTableBSD returns addresses on Darwin/BSD.
// Returns loopback addresses for lo0. getifaddrs via dlsym crashes on APE.
func interfaceAddrTableBSD(ifi *Interface) ([]Addr, error) {
	if ifi != nil && ifi.Name != "lo0" {
		return nil, nil
	}
	return []Addr{
		&IPNet{IP: IPv4(127, 0, 0, 1), Mask: CIDRMask(8, 32)},
		&IPNet{IP: IPv6loopback, Mask: CIDRMask(128, 128)},
	}, nil
}

// interfaceAddrTableIOCTL uses ioctl to enumerate addresses.
func interfaceAddrTableIOCTL(ifi *Interface) ([]Addr, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return nil, os.NewSyscallError("socket", err)
	}
	defer syscall.Close(fd)

	var ifat []Addr

	// Get interface list via SIOCGIFCONF.
	var ifconf struct {
		IfcLen  int32
		_pad    [4]byte
		IfcBuf  unsafe.Pointer
	}
	buf := make([]byte, 4096)
	ifconf.IfcBuf = unsafe.Pointer(&buf[0])
	ifconf.IfcLen = int32(len(buf))

	_, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, uintptr(fd), _SIOCGIFCONF, uintptr(unsafe.Pointer(&ifconf)), 0, 0, 0)
	if errno != 0 {
		return nil, os.NewSyscallError("ioctl(SIOCGIFCONF)", errno)
	}

	const ifreqSize = 40
	seen := make(map[string]bool)

	for off := 0; off+ifreqSize <= int(ifconf.IfcLen); off += ifreqSize {
		ifr := buf[off : off+ifreqSize]
		name := cBytesToGo(ifr[:16])
		if name == "" {
			continue
		}
		if ifi != nil && ifi.Name != name {
			continue
		}

		// Get IPv4 address.
		var ifreq [40]byte
		copy(ifreq[:16], name)
		r := ioctl(fd, _SIOCGIFADDR, unsafe.Pointer(&ifreq[0]))
		if r >= 0 {
			sa := (*syscall.RawSockaddrInet4)(unsafe.Pointer(&ifreq[16]))
			if sa.Family == syscall.AF_INET {
				ip := IPv4(byte(sa.Addr[0]), byte(sa.Addr[1]), byte(sa.Addr[2]), byte(sa.Addr[3]))

				// Get netmask.
				copy(ifreq[:16], name)
				r = ioctl(fd, _SIOCGIFNETMASK, unsafe.Pointer(&ifreq[0]))
				var mask IPMask
				if r >= 0 {
					sa2 := (*syscall.RawSockaddrInet4)(unsafe.Pointer(&ifreq[16]))
					mask = IPv4Mask(byte(sa2.Addr[0]), byte(sa2.Addr[1]), byte(sa2.Addr[2]), byte(sa2.Addr[3]))
				} else {
					mask = CIDRMask(32, 32)
				}

				ifat = append(ifat, &IPNet{IP: ip, Mask: mask})
				seen[name] = true
			}
		}
	}

	// Read IPv6 addresses from /proc/net/if_inet6.
	readProcNetIfInet6Addrs(&ifat, ifi)

	return ifat, nil
}

// readProcNetIfInet6Addrs reads IPv6 addresses from /proc/net/if_inet6.
func readProcNetIfInet6Addrs(ifat *[]Addr, ifi *Interface) {
	fd, err := open("/proc/net/if_inet6")
	if err != nil {
		return
	}
	defer fd.close()

	for l, ok := fd.readLine(); ok; l, ok = fd.readLine() {
		f := splitAtBytes(l, " \r\t\n")
		if len(f) < 6 {
			continue
		}

		name := f[5]
		if ifi != nil && ifi.Name != name {
			continue
		}

		// Parse prefix length.
		prefixLen := 0
		for i := 0; i+1 < len(f[2]); i += 2 {
			b, _ := xtoi2(f[2][i:i+2], 0)
			prefixLen = prefixLen*256 + int(b)
		}

		// Parse 32-char hex IPv6 address.
		var ip [16]byte
		for i := 0; i+1 < len(f[0]); i += 2 {
			b, _ := xtoi2(f[0][i:i+2], 0)
			ip[i/2] = b
		}

		*ifat = append(*ifat, &IPNet{
			IP:   IP(ip[:]),
			Mask: CIDRMask(prefixLen, 8*IPv6len),
		})
	}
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
