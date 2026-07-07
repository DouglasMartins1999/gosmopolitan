// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo && (unix || js || wasip1)

package net

import "context"

func (r *Resolver) lookupHostCosmoWindows(ctx context.Context, host string) ([]string, bool, error) {
	return nil, false, nil
}

func (r *Resolver) lookupIPCosmoWindows(ctx context.Context, network, host string) ([]IPAddr, bool, error) {
	return nil, false, nil
}
