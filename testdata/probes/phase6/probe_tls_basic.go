// Phase 6 probe: TLS diagnostic (simplified)
//
// Tests basic TLS handshake to isolate whether TLS works at all.
package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"os"
	"time"
)

var localhostCert tls.Certificate

func init() {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"Test Co"},
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.IPv4(127, 0, 0, 1)},
		DNSNames:              []string{"localhost"},
	}

	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil {
		panic(err)
	}

	localhostCert = tls.Certificate{
		Certificate: [][]byte{certDER},
		PrivateKey:  key,
	}
}

func main() {
	// Test 1: TCP works
	fmt.Println("=== Test 1: TCP connection ===")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Printf("FAIL: TCP listen: %v\n", err)
		os.Exit(1)
	}
	defer ln.Close()

	go func() {
		c, _ := ln.Accept()
		if c != nil {
			c.Write([]byte("hello"))
			c.Close()
		}
	}()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		fmt.Printf("FAIL: TCP dial: %v\n", err)
		os.Exit(1)
	}
	buf := make([]byte, 5)
	conn.Read(buf)
	conn.Close()
	fmt.Printf("PASS: TCP echo got %q\n", string(buf))

	// Test 2: Basic TLS handshake
	fmt.Println("\n=== Test 2: Basic TLS handshake ===")
	config := &tls.Config{
		Certificates: []tls.Certificate{localhostCert},
	}

	listener, err := tls.Listen("tcp", "127.0.0.1:0", config)
	if err != nil {
		fmt.Printf("FAIL: TLS listen: %v\n", err)
		os.Exit(1)
	}
	defer listener.Close()

	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- fmt.Errorf("accept: %w", err)
			return
		}
		defer conn.Close()
		// Try to read to force handshake completion
		buf := make([]byte, 1)
		_, err = conn.Read(buf)
		if err != nil {
			serverErr <- fmt.Errorf("server read: %w", err)
			return
		}
		serverErr <- nil
	}()

	clientConfig := &tls.Config{InsecureSkipVerify: true}
	clientConn, err := tls.Dial("tcp", listener.Addr().String(), clientConfig)
	if err != nil {
		fmt.Printf("FAIL: TLS dial: %v\n", err)
		os.Exit(1)
	}
	defer clientConn.Close()

	// Write to trigger server read
	clientConn.Write([]byte("x"))

	// Wait for server result
	select {
	case err := <-serverErr:
		if err != nil {
			fmt.Printf("FAIL: Server side error: %v\n", err)
			os.Exit(1)
		}
	case <-time.After(5 * time.Second):
		fmt.Println("FAIL: Timeout waiting for server")
		os.Exit(1)
	}

	fmt.Printf("PASS: TLS handshake completed\n")
	fmt.Printf("  Version: %x\n", clientConn.ConnectionState().Version)
	fmt.Printf("  CipherSuite: %x\n", clientConn.ConnectionState().CipherSuite)
}
