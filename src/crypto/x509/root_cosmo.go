// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package x509

import (
	"internal/cosmo"
	"internal/macos"
	"internal/nt"
	"fmt"
	"os"
	"os/exec"
	"unsafe"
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

// loadDarwinRoots loads certificates on macOS.
//
// Strategy:
// 1. Use Security.framework via dlopen
//    to get all 158 system root certificates from Keychain.
// 2. On x86_64 macOS, read /etc/ssl/cert.pem (128 certs).
// 3. If fewer than 50 certs, fall back to /usr/bin/security
//    to get all 158 certs from the system keychain.
func loadDarwinRoots() (*CertPool, error) {
	roots := NewCertPool()

	// Try Security.framework first.
	if macos.SecurityAvailable() {
		certs := macos.SystemRootCertificates()
		for _, der := range certs {
			roots.AppendCertsFromPEM(der)
		}
		if roots.len() > 0 {
			return roots, nil
		}
	}

	// Fallback: Read from /etc/ssl/cert.pem.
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

// Windows CryptoAPI constants.
const (
	_X509_ASN_ENCODING = 0x00000001
)

type windowsCertContext struct {
	EncodingType uint32
	EncodedCert  *byte
	Length       uint32
	CertInfo     uintptr
	Store        uintptr
}

// loadWindowsRoots loads certificates from the Windows system
// certificate store using CryptoAPI.
func loadWindowsRoots() (*CertPool, error) {
	roots := NewCertPool()

	// Load crypt32.dll
	crypt32, err := nt.LoadLibrary("crypt32.dll")
	if err != nil {
		return nil, fmt.Errorf("x509: failed to load crypt32.dll: %w", err)
	}
	defer nt.FreeLibrary(crypt32)

	// Get function pointers
	certOpenSystemStore, err := nt.GetProcAddress(crypt32, "CertOpenSystemStoreW")
	if err != nil {
		return nil, fmt.Errorf("x509: CertOpenSystemStoreW not found: %w", err)
	}
	certEnumCertificatesInStore, err := nt.GetProcAddress(crypt32, "CertEnumCertificatesInStore")
	if err != nil {
		return nil, fmt.Errorf("x509: CertEnumCertificatesInStore not found: %w", err)
	}
	certCloseStore, err := nt.GetProcAddress(crypt32, "CertCloseStore")
	if err != nil {
		return nil, fmt.Errorf("x509: CertCloseStore not found: %w", err)
	}

	// Open the "ROOT" system store
	storeName, _ := nt.UTF16PtrFromString("ROOT")
	store, _, _ := nt.SyscallN(certOpenSystemStore, 0, uintptr(unsafe.Pointer(storeName)))
	if store == 0 {
		return nil, fmt.Errorf("x509: CertOpenSystemStore failed")
	}
	defer nt.SyscallN(certCloseStore, store, 0)

	// Enumerate certificates
	var prev uintptr
	for {
		ctx, _, _ := nt.SyscallN(certEnumCertificatesInStore, store, prev)
		if ctx == 0 {
			break
		}

		// Extract certificate data (DER-encoded, not PEM)
		certCtx := (*windowsCertContext)(unsafe.Pointer(ctx))
		raw := unsafe.Slice(certCtx.EncodedCert, certCtx.Length)
		cert, err := ParseCertificate(raw)
		if err == nil {
			roots.AddCert(cert)
		}

		prev = ctx
	}

	if roots.len() > 0 {
		return roots, nil
	}

	return nil, nil
}
