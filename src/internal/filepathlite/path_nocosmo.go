// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo

package filepathlite

func windowsHostPath(path string) string { return path }

func isWindowsDevicePath(path string) bool { return false }
