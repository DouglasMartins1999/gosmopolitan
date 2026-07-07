// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package net

import (
	"internal/runtime/syscall/cosmo"
	"os"
	"syscall"
	"unsafe"
)

const (
	darwinCTL_NET       = 4
	darwinAF_ROUTE      = 17
	darwinNET_RT_IFLIST = 3
	darwinSYS___sysctl  = 202

	darwinRTM_IFINFO  = 14
	darwinRTM_NEWADDR = 12

	darwinRTAX_NETMASK = 2
	darwinRTAX_IFP     = 4
	darwinRTAX_IFA     = 5
	darwinRTAX_MAX     = 8

	darwinAF_LINK  = 18
	darwinAF_INET  = 2
	darwinAF_INET6 = 30

	darwinIFF_UP          = 1
	darwinIFF_BROADCAST   = 2
	darwinIFF_LOOPBACK    = 8
	darwinIFF_POINTOPOINT = 16
	darwinIFF_RUNNING     = 64
	darwinIFF_PROMISC     = 256
	darwinIFF_MULTICAST   = 32768
)

// interfaceTableDarwin enumerates network interfaces on macOS using
// sysctl NET_RT_IFLIST. This avoids the need for getifaddrs/dlsym
// which requires a codesigned APE loader on modern macOS.
func interfaceTableDarwin(ifindex int) ([]Interface, error) {
	buf, err := sysctlNetRTIfList()
	if err != nil {
		return nil, err
	}
	if len(buf) == 0 {
		return nil, nil
	}

	var ift []Interface
	for off := 0; off < len(buf); {
		if off+3 > len(buf) {
			break
		}
		hdr := (*darwinRtMsghdr)(unsafe.Pointer(&buf[off]))
		if hdr.Msglen == 0 {
			break
		}
		msgEnd := off + int(hdr.Msglen)
		if msgEnd > len(buf) {
			break
		}

		if hdr.Type == darwinRTM_IFINFO {
			ifi := parseIfInfo(buf[off:msgEnd])
			if ifi != nil {
				if ifindex == 0 || ifindex == ifi.Index {
					ift = append(ift, *ifi)
					if ifindex == ifi.Index {
						return ift, nil
					}
				}
			}
		}

		off = msgEnd
	}
	return ift, nil
}

// interfaceAddrTableDarwin enumerates interface addresses on macOS
// using sysctl NET_RT_IFLIST.
func interfaceAddrTableDarwin(ifi *Interface) ([]Addr, error) {
	buf, err := sysctlNetRTIfList()
	if err != nil {
		return nil, err
	}
	if len(buf) == 0 {
		return nil, nil
	}

	var ifat []Addr
	for off := 0; off < len(buf); {
		if off+3 > len(buf) {
			break
		}
		hdr := (*darwinRtMsghdr)(unsafe.Pointer(&buf[off]))
		if hdr.Msglen == 0 {
			break
		}
		msgEnd := off + int(hdr.Msglen)
		if msgEnd > len(buf) {
			break
		}

		if hdr.Type == darwinRTM_NEWADDR {
			addrs := parseNewAddr(buf[off:msgEnd])
			if addrs != nil {
				if ifi == nil || ifi.Index == addrs.index {
					ifat = append(ifat, addrs.addrs...)
				}
			}
		}

		off = msgEnd
	}
	return ifat, nil
}

// --- sysctl wrapper ---

func sysctlNetRTIfList() ([]byte, error) {
	mib := []int32{darwinCTL_NET, darwinAF_ROUTE, 0, 0, darwinNET_RT_IFLIST, 0}
	mibPtr := uintptr(unsafe.Pointer(&mib[0]))
	mibLen := uintptr(len(mib))

	var n uintptr
	r1, _, errno := cosmo.RawSyscallDarwin(darwinSYS___sysctl, mibPtr, mibLen, 0, uintptr(unsafe.Pointer(&n)), 0, 0)
	_ = r1
	if errno != 0 {
		return nil, os.NewSyscallError("sysctl(size)", syscall.Errno(errno))
	}
	if n == 0 {
		return nil, nil
	}

	buf := make([]byte, n)
	r2, _, errno2 := cosmo.RawSyscallDarwin(darwinSYS___sysctl, mibPtr, mibLen, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0, 0)
	_ = r2
	if errno2 != 0 {
		return nil, os.NewSyscallError("sysctl", syscall.Errno(errno2))
	}
	return buf[:n], nil
}

// --- message parsing ---

type darwinRtMsghdr struct {
	Msglen  uint16
	Version uint8
	Type    uint8
}

type darwinIfMsghdr struct {
	Msglen  uint16
	Version uint8
	Type    uint8
	Addrs   int32
	Flags   int32
	Index   uint16
	_       [2]byte
	// if_data (96 bytes) follows at offset 16.
}

// MTU returns the interface MTU.  fi_mtu is at offset 8 within if_data.
func (m *darwinIfMsghdr) MTU() int {
	p := (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(m)) + 16 + 8))
	return int(*p)
}

type darwinIfaMsghdr struct {
	Msglen  uint16
	Version uint8
	Type    uint8
	Addrs   int32
	Flags   int32
	Index   uint16
	_       [2]byte
	Metric  int32
}

type darwinSockaddrDl struct {
	Len    uint8
	Family uint8
	Index  uint16
	Type   uint8
	Nlen   uint8
	Alen   uint8
	Slen   uint8
	Data   [12]byte
}

func (s *darwinSockaddrDl) Name() string {
	if s.Nlen == 0 {
		return ""
	}
	n := int(s.Nlen)
	if n > len(s.Data) {
		n = len(s.Data)
	}
	return string(s.Data[:n])
}

func parseIfInfo(data []byte) *Interface {
	if len(data) < 16 {
		return nil
	}
	m := (*darwinIfMsghdr)(unsafe.Pointer(&data[0]))
	ifi := &Interface{
		Index: int(m.Index),
		Flags: darwinLinkFlags(m.Flags),
		MTU:   m.MTU(),
	}

	// Sockaddrs follow the fixed-size header.
	hdrSize := 112 // sizeof(struct if_msghdr) on Darwin arm64
	if int(m.Msglen) > hdrSize {
		addrs := darwinParseAddrs(m.Addrs, data[hdrSize:int(m.Msglen)])
		if addrs[darwinRTAX_IFP] != nil {
			sdl := (*darwinSockaddrDl)(addrs[darwinRTAX_IFP])
			ifi.Name = sdl.Name()
			if sdl.Alen > 0 && int(sdl.Nlen)+int(sdl.Alen) <= len(sdl.Data) {
				hw := make([]byte, sdl.Alen)
				copy(hw, sdl.Data[sdl.Nlen:sdl.Nlen+sdl.Alen])
				ifi.HardwareAddr = hw
			}
		}
	}
	return ifi
}

type parsedAddrs struct {
	index int
	addrs []Addr
}

func parseNewAddr(data []byte) *parsedAddrs {
	if len(data) < 20 {
		return nil
	}
	m := (*darwinIfaMsghdr)(unsafe.Pointer(&data[0]))
	result := &parsedAddrs{index: int(m.Index)}

	hdrSize := 20 // sizeof(struct ifa_msghdr) on Darwin arm64
	if int(m.Msglen) > hdrSize {
		addrs := darwinParseAddrs(m.Addrs, data[hdrSize:int(m.Msglen)])

		var ip IP
		var mask IPMask

		if addrs[darwinRTAX_IFA] != nil {
			ip = darwinSockaddrIP(addrs[darwinRTAX_IFA])
		}
		if addrs[darwinRTAX_NETMASK] != nil {
			mask = darwinSockaddrMask(addrs[darwinRTAX_NETMASK])
		}

		if ip != nil && mask != nil {
			result.addrs = append(result.addrs, &IPNet{IP: ip, Mask: mask})
		}
	}
	return result
}

// darwinParseAddrs walks the sockaddr list indicated by bitmask.
func darwinParseAddrs(addrsBitmask int32, data []byte) []unsafe.Pointer {
	var addrs [darwinRTAX_MAX]unsafe.Pointer
	if len(data) == 0 {
		return addrs[:]
	}
	bitmask := uint32(addrsBitmask)
	base := uintptr(unsafe.Pointer(&data[0]))
	off := 0
	for i := 0; i < darwinRTAX_MAX; i++ {
		if bitmask&(1<<i) == 0 {
			continue
		}
		if off >= len(data) {
			break
		}
		p := unsafe.Pointer(base + uintptr(off))
		lenField := data[off]
		addrs[i] = p
		// RTM_NEWADDR sockaddrs are rounded up to 4-byte boundaries.
		// This matches Darwin's routing dump layout for compact IPv4 masks
		// while keeping IPv6 sockaddrs tightly packed at 28 bytes.
		sz := int(lenField)
		if sz == 0 {
			sz = 4
		} else if sz%4 != 0 {
			sz += 4 - sz%4
		}
		off += sz
	}
	return addrs[:]
}

func darwinSockaddrIP(p unsafe.Pointer) IP {
	family := *(*uint8)(unsafe.Pointer(uintptr(p) + 1))
	switch family {
	case darwinAF_INET:
		sin := (*darwinSockaddrInet)(p)
		return IPv4(sin.Addr[0], sin.Addr[1], sin.Addr[2], sin.Addr[3])
	case darwinAF_INET6:
		sin6 := (*darwinSockaddrInet6)(p)
		ip := make(IP, IPv6len)
		copy(ip, sin6.Addr[:])
		// Darwin may encode the zone ID for link-local addresses into bytes 2:4
		// of the address in routing socket dumps. Normalize it back out so the
		// IP matches the behavior of the native net package.
		if len(ip) == IPv6len && ip[0] == 0xfe && ip[1]&0xc0 == 0x80 {
			ip[2] = 0
			ip[3] = 0
		}
		return ip
	}
	return nil
}

func darwinSockaddrMask(p unsafe.Pointer) IPMask {
	family := *(*uint8)(unsafe.Pointer(uintptr(p) + 1))
	switch family {
	case darwinAF_INET:
		sin := (*darwinSockaddrInet)(p)
		return IPv4Mask(sin.Addr[0], sin.Addr[1], sin.Addr[2], sin.Addr[3])
	case darwinAF_INET6:
		sin6 := (*darwinSockaddrInet6)(p)
		mask := make(IPMask, IPv6len)
		copy(mask, sin6.Addr[:])
		return mask
	}
	return nil
}

type darwinSockaddrInet struct {
	Len    uint8
	Family uint8
	Port   uint16
	Addr   [4]byte
	Zero   [8]byte
}

type darwinSockaddrInet6 struct {
	Len      uint8
	Family   uint8
	Port     uint16
	Flowinfo uint32
	Addr     [16]byte
	ScopeID  uint32
}

func darwinLinkFlags(rawFlags int32) Flags {
	var f Flags
	if rawFlags&darwinIFF_UP != 0 {
		f |= FlagUp
	}
	if rawFlags&darwinIFF_RUNNING != 0 {
		f |= FlagRunning
	}
	if rawFlags&darwinIFF_BROADCAST != 0 {
		f |= FlagBroadcast
	}
	if rawFlags&darwinIFF_LOOPBACK != 0 {
		f |= FlagLoopback
	}
	if rawFlags&darwinIFF_POINTOPOINT != 0 {
		f |= FlagPointToPoint
	}
	if rawFlags&darwinIFF_MULTICAST != 0 {
		f |= FlagMulticast
	}
	return f
}
