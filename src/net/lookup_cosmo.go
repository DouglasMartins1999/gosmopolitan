// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package net

import (
	"context"
	"internal/cosmo"
	"os"
	"syscall"
)

func (r *Resolver) lookupHostCosmoWindows(ctx context.Context, host string) ([]string, bool, error) {
	if !cosmo.IsWindows() {
		return nil, false, nil
	}
	ips, _, err := r.lookupIPCosmoWindows(ctx, "ip", host)
	if err != nil {
		return nil, true, err
	}
	addrs := make([]string, 0, len(ips))
	for _, ip := range ips {
		addrs = append(addrs, ip.String())
	}
	return addrs, true, nil
}

func (r *Resolver) lookupIPCosmoWindows(ctx context.Context, network, host string) ([]IPAddr, bool, error) {
	if !cosmo.IsWindows() {
		return nil, false, nil
	}
	var family int
	switch ipVersion(network) {
	case '4':
		family = syscall.AF_INET
	case '6':
		family = syscall.AF_INET6
	default:
		family = syscall.AF_UNSPEC
	}
	type ret struct {
		addrs []IPAddr
		err   error
	}
	ch := make(chan ret, 1)
	go func() {
		addrs, err := syscall.CosmoHostLookupIP(host, family)
		if err != nil {
			ch <- ret{err: newDNSError(cosmoHostLookupError(err), host, "")}
			return
		}
		ips := make([]IPAddr, 0, len(addrs))
		for _, addr := range addrs {
			switch addr.IPLen {
			case 4:
				ips = append(ips, IPAddr{IP: copyIP(addr.IP[12:16])})
			case 16:
				ips = append(ips, IPAddr{IP: copyIP(addr.IP[:]), Zone: zoneCache.name(int(addr.ZoneID))})
			}
		}
		ch <- ret{addrs: ips}
	}()
	select {
	case r := <-ch:
		return r.addrs, true, r.err
	case <-ctx.Done():
		return nil, true, newDNSError(mapErr(ctx.Err()), host, "")
	}
}

func cosmoHostLookupError(err error) error {
	switch err {
	case syscall.Errno(11001), syscall.Errno(9003), syscall.Errno(9501):
		return errNoSuchHost
	default:
		return os.NewSyscallError("getaddrinfow", err)
	}
}
