// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

import "unsafe"

var tls_g_darwin uintptr

// osSetupTLS sets up TLS for a new thread on cosmo/amd64.
// On Darwin host, the TLS is managed by the host pthread library.
// The new thread inherits the TLS base from the host, and our
// load_g/save_g functions use %gs:0x30 which is Darwin's reserved
// Go TLS slot.
//
// No additional setup is needed here because:
// 1. The thread was created via pthread_create (in newosproc0)
// 2. Darwin's pthread library sets up the TLS base automatically
// 3. Our load_g/save_g use the fixed offset 0x30 which is always
//    available in Darwin's TLS for Go
//
// The actual g storage is handled by the thread entry point
// (darwinThreadEntry) which calls save_g to store the initial g.
//
//go:nosplit
func osSetupTLS(mp *m) {
	// No-op for cosmo/amd64.
	// TLS setup is handled by load_g/save_g in tls_amd64.s
	// and the thread entry point darwinThreadEntry.
	_ = mp
}

func readTLSBase() uintptr

// initTLSDarwinAmd64 discovers Darwin's usable TLS slot for g on x86_64.
// It mirrors the arm64 cosmo bootstrap, but reads the pthread base from %gs:0.
//
//go:nosplit
func initTLSDarwinAmd64() {
	if !cosmoIsDarwin() {
		return
	}
	base := readTLSBase()
	tlsinitCosmoDarwin(&tls_g_darwin, (*[_PTHREAD_KEYS_MAX]uintptr)(unsafe.Pointer(base)))
}
