// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package net

import (
	"strconv"
	"unsafe"
)

// These directives tell the Go linker about Cosmopolitan libc symbols
// that the assembly trampolines (asm_cosmo_amd64.s / asm_cosmo_arm64.s) call.
//
//go:cgo_import_static getifaddrs
//go:cgo_import_static freeifaddrs
//go:cgo_import_static if_nametoindex
//go:cgo_import_static ioctl

// Cosmopolitan C struct layouts matching libc/sock/ifaddrs.h
// and libc/sock/struct/sockaddr.h.

// cosmoIfaddrs matches struct ifaddrs from libc/sock/ifaddrs.h.
// Layout on amd64:
//
//	offset 0:  ifa_next      (8 bytes, pointer)
//	offset 8:  ifa_name      (8 bytes, pointer)
//	offset 16: ifa_flags     (4 bytes, unsigned)
//	offset 20: padding       (4 bytes, alignment)
//	offset 24: ifa_addr      (8 bytes, pointer)
//	offset 32: ifa_netmask   (8 bytes, pointer)
//	offset 40: ifa_broadaddr (8 bytes, pointer, union with ifa_dstaddr)
//	offset 48: ifa_data      (8 bytes, pointer)
//	total: 56 bytes
type cosmoIfaddrs struct {
	Ifa_next      *cosmoIfaddrs
	Ifa_name      *byte
	Ifa_flags     uint32
	_pad0         [4]byte
	Ifa_addr      *cosmoSockaddr
	Ifa_netmask   *cosmoSockaddr
	Ifa_broadaddr *cosmoSockaddr
	Ifa_data      unsafe.Pointer
}

// cosmoSockaddr matches struct sockaddr from libc/sock/struct/sockaddr.h.
// Linux+NT ABI: sa_family (uint16) + sa_data (14 bytes).
type cosmoSockaddr struct {
	Sa_family uint16
	Sa_data   [14]byte
}

// cosmoSockaddrIn matches struct sockaddr_in for AF_INET.
type cosmoSockaddrIn struct {
	Sin_family uint16
	Sin_port   uint16
	Sin_addr   [4]byte
	Sin_zero   [8]byte
}

// cosmoSockaddrIn6 matches struct sockaddr_in6 for AF_INET6.
type cosmoSockaddrIn6 struct {
	Sin6_family   uint16
	Sin6_port     uint16
	Sin6_flowinfo uint32
	Sin6_addr     [16]byte
	Sin6_scope_id uint32
}

// Assembly trampolines (defined in asm_cosmo_amd64.s / asm_cosmo_arm64.s).

func cosmoGetifaddrs(ifap **cosmoIfaddrs) int32
func cosmoFreeifaddrs(ifap *cosmoIfaddrs)
func cosmoIfNametoindex(name *byte) uint32
func cosmoIoctl(fd int32, request uint64, arg unsafe.Pointer) int32

// Helper to convert a C string to a Go string.
func cStringToGo(p *byte) string {
	if p == nil {
		return ""
	}
	// Find length by scanning for null terminator.
	n := 0
	for ptr := p; *ptr != 0; n++ {
		ptr = (*byte)(unsafe.Add(unsafe.Pointer(ptr), 1))
	}
	return string(unsafe.Slice(p, n))
}

// cosmoGetifaddrsWrapper calls getifaddrs and returns a Go-friendly result.
func cosmoGetifaddrsWrapper() (*cosmoIfaddrs, error) {
	var ifap *cosmoIfaddrs
	r := cosmoGetifaddrs(&ifap)
	if r != 0 {
		return nil, syscallERRNO(r)
	}
	return ifap, nil
}

// syscallERRNO converts a C errno return to a Go error.
func syscallERRNO(e int32) error {
	return &errErrno{int(e)}
}

type errErrno struct {
	err int
}

func (e *errErrno) Error() string {
	return "errno " + strconv.Itoa(e.err)
}
