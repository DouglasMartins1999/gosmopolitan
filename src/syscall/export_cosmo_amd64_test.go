// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package syscall

// RawSyscallNoError is exported only to keep the cosmo/amd64 assembly symbol
// linked during syscall package test builds.
var RawSyscallNoError = rawSyscallNoError
