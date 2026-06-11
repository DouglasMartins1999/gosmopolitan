// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

// osSetupTLS sets up TLS for a new thread on cosmo/amd64.
// On Darwin host, the TLS is managed by the host pthread library.
// The new thread inherits the TLS base from the host, and our
// load_g/save_g functions use the discovered TLS slot offset
// stored in runtime.tls_g_darwin.
//
//go:nosplit
func osSetupTLS(mp *m) {
	// No-op for cosmo/amd64.
	// TLS setup is handled by load_g/save_g in tls_amd64.s
	// and the thread entry point darwinThreadEntry.
}
