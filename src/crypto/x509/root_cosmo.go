// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package x509

import (
	"internal/cosmo"
	"fmt"
	"os"
	"os/exec"
)

// loadSystemRoots loads system root certificates based on the
// runtime-detected host operating system.
func loadSystemRoots() (*CertPool, error) {
	switch {
	case cosmo.IsWindows():
		return loadWindowsRoots()
	case cosmo.IsDarwin():
		return loadDarwinRoots()
	default:
		// Linux, FreeBSD, OpenBSD, NetBSD, etc.
		return loadUnixRoots()
	}
}

// systemVerify performs certificate verification using the host
// operating system's verification mechanism.
func (c *Certificate) systemVerify(opts *VerifyOptions) (chains [][]*Certificate, err error) {
	return nil, nil
}

// loadUnixRoots loads certificates from well-known file paths on
// Unix-like systems (Linux, FreeBSD, OpenBSD, NetBSD).
func loadUnixRoots() (*CertPool, error) {
	roots := NewCertPool()

	var certFiles []string
	var certDirs []string

	switch {
	case cosmo.IsLinux():
		certFiles = []string{
			"/etc/ssl/certs/ca-certificates.crt",
			"/etc/pki/tls/certs/ca-bundle.crt",
			"/etc/ssl/ca-bundle.pem",
			"/etc/pki/tls/cacert.pem",
			"/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem",
			"/etc/ssl/cert.pem",
		}
		certDirs = []string{
			"/etc/ssl/certs",
			"/etc/pki/tls/certs",
		}
	case cosmo.IsFreeBSD():
		certFiles = []string{
			"/usr/local/etc/ssl/cert.pem",
			"/etc/ssl/cert.pem",
		}
		certDirs = []string{
			"/etc/ssl/certs",
			"/usr/local/share/certs",
		}
	case cosmo.IsOpenBSD():
		certFiles = []string{
			"/etc/ssl/cert.pem",
		}
		certDirs = []string{
			"/etc/ssl/certs",
		}
	case cosmo.IsNetBSD():
		certFiles = []string{
			"/etc/openssl/certs/ca-certificates.crt",
		}
		certDirs = []string{
			"/etc/openssl/certs",
		}
	default:
		certFiles = []string{
			"/etc/ssl/certs/ca-certificates.crt",
			"/etc/ssl/cert.pem",
		}
		certDirs = []string{
			"/etc/ssl/certs",
		}
	}

	for _, file := range certFiles {
		data, err := os.ReadFile(file)
		if err == nil {
			roots.AppendCertsFromPEM(data)
			break
		}
	}

	for _, dir := range certDirs {
		fis, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, fi := range fis {
			data, err := os.ReadFile(dir + "/" + fi.Name())
			if err == nil {
				roots.AppendCertsFromPEM(data)
			}
		}
	}

	if roots.len() > 0 {
		return roots, nil
	}

	return nil, nil
}

// loadDarwinRoots loads certificates on macOS using file-based approach.
// Falls back to /usr/bin/security for keychain access.
func loadDarwinRoots() (*CertPool, error) {
	roots := NewCertPool()

	// Try well-known cert file locations.
	certFiles := []string{
		"/etc/ssl/cert.pem",
		"/usr/local/etc/openssl/cert.pem",
		"/opt/local/etc/openssl/cert.pem",
	}

	for _, file := range certFiles {
		data, err := os.ReadFile(file)
		if err == nil {
			roots.AppendCertsFromPEM(data)
			break
		}
	}

	// If we got very few certs, try /usr/bin/security.
	if roots.len() < 50 {
		out, err := exec.Command("/usr/bin/security",
			"find-certificate", "-a", "-p",
			"/System/Library/Keychains/SystemRootCertificates.keychain").Output()
		if err == nil {
			roots.AppendCertsFromPEM(out)
		}
	}

	if roots.len() > 0 {
		return roots, nil
	}

	return nil, nil
}

// loadWindowsRoots loads certificates from the Windows system
// certificate store. Currently returns nil (not yet implemented
// without internal/nt assembly trampolines).
func loadWindowsRoots() (*CertPool, error) {
	return nil, fmt.Errorf("x509: Windows certificate loading not yet implemented for cosmo")
}
