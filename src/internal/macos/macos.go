// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

// Package macos provides access to macOS Security.framework for
// certificate loading. It uses dlopen to load Security.framework
// dynamically. If the framework is unavailable, the caller
// should fall back to file-based certificate loading.
package macos

import (
	"internal/nt"
	"unsafe"
)

// Security.framework function pointers.
var (
	secTrustCopyAnchorCertificates uintptr
	secCertificateCopyData         uintptr
	cfRelease                      uintptr
	cfArrayGetCount                uintptr
	cfArrayGetValueAtIndex         uintptr
	cfDataGetBytePtr               uintptr
	cfDataGetLength                uintptr
)

// securityAvailable indicates if Security.framework was loaded.
var securityAvailable bool

func init() {
	// Try to load Security.framework via dlopen.
	// If the framework is unavailable, we'll use file-based fallback.
	security, err := nt.LoadLibrary("Security.framework/Security")
	if err != nil {
		return
	}

	coreFoundation, err := nt.LoadLibrary("CoreFoundation.framework/CoreFoundation")
	if err != nil {
		nt.FreeLibrary(security)
		return
	}

	// Get function pointers from Security.framework.
	secTrustCopyAnchorCertificates, _ = nt.GetProcAddress(security, "SecTrustCopyAnchorCertificates")
	secCertificateCopyData, _ = nt.GetProcAddress(security, "SecCertificateCopyData")
	if secTrustCopyAnchorCertificates == 0 || secCertificateCopyData == 0 {
		nt.FreeLibrary(security)
		nt.FreeLibrary(coreFoundation)
		return
	}

	// Get function pointers from CoreFoundation.framework.
	cfRelease, _ = nt.GetProcAddress(coreFoundation, "CFRelease")
	cfArrayGetCount, _ = nt.GetProcAddress(coreFoundation, "CFArrayGetCount")
	cfArrayGetValueAtIndex, _ = nt.GetProcAddress(coreFoundation, "CFArrayGetValueAtIndex")
	cfDataGetBytePtr, _ = nt.GetProcAddress(coreFoundation, "CFDataGetBytePtr")
	cfDataGetLength, _ = nt.GetProcAddress(coreFoundation, "CFDataGetLength")

	if cfRelease == 0 || cfArrayGetCount == 0 || cfArrayGetValueAtIndex == 0 ||
		cfDataGetBytePtr == 0 || cfDataGetLength == 0 {
		nt.FreeLibrary(security)
		nt.FreeLibrary(coreFoundation)
		return
	}

	securityAvailable = true
}

// SecurityAvailable reports if Security.framework was loaded.
// When true, we can use SecTrustCopyAnchorCertificates to get
// all system root certificates (158 certs).
// When false, we must use file-based fallback.
func SecurityAvailable() bool {
	return securityAvailable
}

// SystemRootCertificates returns all system root certificates
// from the macOS Keychain using Security.framework.
// Returns nil if Security.framework is not available.
//
// This function uses SecTrustCopyAnchorCertificates which returns
// a CFArray of SecCertificateRef. Each certificate is then
// exported to DER format using SecCertificateCopyData.
func SystemRootCertificates() [][]byte {
	if !securityAvailable {
		return nil
	}

	// Call SecTrustCopyAnchorCertificates(NULL, &anchors)
	var anchors uintptr
	r, _, _ := nt.SyscallN(secTrustCopyAnchorCertificates, 0, uintptr(unsafe.Pointer(&anchors)))
	if r == 0 || anchors == 0 {
		return nil
	}
	defer nt.SyscallN(cfRelease, anchors)

	// Get count of certificates.
	count, _, _ := nt.SyscallN(cfArrayGetCount, anchors)
	if count == 0 {
		return nil
	}

	// Extract each certificate.
	var certs [][]byte
	for i := uintptr(0); i < count; i++ {
		// Get certificate at index.
		cert, _, _ := nt.SyscallN(cfArrayGetValueAtIndex, anchors, i)
		if cert == 0 {
			continue
		}

		// Get DER data from certificate.
		data, _, _ := nt.SyscallN(secCertificateCopyData, cert)
		if data == 0 {
			continue
		}

		// Get pointer and length of DER data.
		ptr, _, _ := nt.SyscallN(cfDataGetBytePtr, data)
		length, _, _ := nt.SyscallN(cfDataGetLength, data)
		if ptr == 0 || length == 0 {
			nt.SyscallN(cfRelease, data)
			continue
		}

		// Copy DER data to Go slice.
		der := make([]byte, length)
		copy(der, unsafe.Slice((*byte)(unsafe.Pointer(ptr)), length))
		certs = append(certs, der)

		nt.SyscallN(cfRelease, data)
	}

	return certs
}
