// Phase 6 probe: TLS complex features (ALPN, SNI, certificate verification)
//
// Tests advanced TLS features that many production services require.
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
	failures := 0

	// Test 1: TLS with ALPN negotiation
	fmt.Println("=== Test 1: TLS with ALPN ===")
	if err := testALPN(); err != nil {
		fmt.Printf("FAIL: ALPN: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: ALPN")
	}

	// Test 2: TLS with SNI (Server Name Indication)
	fmt.Println("\n=== Test 2: TLS with SNI ===")
	if err := testSNI(); err != nil {
		fmt.Printf("FAIL: SNI: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: SNI")
	}

	// Test 3: Certificate verification with custom roots
	fmt.Println("\n=== Test 3: Custom certificate verification ===")
	if err := testCustomVerify(); err != nil {
		fmt.Printf("FAIL: Custom verify: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: Custom verification")
	}

	// Test 4: TLS 1.3 explicit
	fmt.Println("\n=== Test 4: TLS 1.3 ===")
	if err := testTLS13(); err != nil {
		fmt.Printf("FAIL: TLS 1.3: %v\n", err)
		failures++
	} else {
		fmt.Println("PASS: TLS 1.3")
	}

	fmt.Printf("\n%d failures\n", failures)
	if failures > 0 {
		os.Exit(1)
	}
}

func testALPN() error {
	config := &tls.Config{
		Certificates:   []tls.Certificate{localhostCert},
		NextProtos:     []string{"h2", "http/1.1"},
	}

	listener, err := tls.Listen("tcp", "127.0.0.1:0", config)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		// Force handshake by reading
		buf := make([]byte, 1)
		conn.Read(buf)
	}()

	clientConfig := &tls.Config{
		InsecureSkipVerify: true,
		NextProtos:         []string{"h2"},
	}

	conn, err := tls.Dial("tcp", listener.Addr().String(), clientConfig)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()

	// Write to trigger server read
	conn.Write([]byte("x"))
	time.Sleep(50 * time.Millisecond)

	cs := conn.ConnectionState()
	if cs.NegotiatedProtocol != "h2" {
		return fmt.Errorf("ALPN negotiated=%q, want h2", cs.NegotiatedProtocol)
	}
	return nil
}

func testSNI() error {
	var receivedSNI string
	config := &tls.Config{
		Certificates: []tls.Certificate{localhostCert},
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			receivedSNI = hello.ServerName
			return nil, nil
		},
	}

	listener, err := tls.Listen("tcp", "127.0.0.1:0", config)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, 1)
		conn.Read(buf)
	}()

	clientConfig := &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         "test.example.com",
	}

	conn, err := tls.Dial("tcp", listener.Addr().String(), clientConfig)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()

	conn.Write([]byte("x"))
	time.Sleep(50 * time.Millisecond)

	if receivedSNI != "test.example.com" {
		return fmt.Errorf("SNI=%q, want test.example.com", receivedSNI)
	}
	return nil
}

func testCustomVerify() error {
	config := &tls.Config{
		Certificates: []tls.Certificate{localhostCert},
	}

	listener, err := tls.Listen("tcp", "127.0.0.1:0", config)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, 1)
		conn.Read(buf)
	}()

	var verifyCalled bool
	clientConfig := &tls.Config{
		InsecureSkipVerify: true,
		VerifyPeerCertificate: func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
			verifyCalled = true
			return nil
		},
	}

	conn, err := tls.Dial("tcp", listener.Addr().String(), clientConfig)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()

	conn.Write([]byte("x"))
	time.Sleep(50 * time.Millisecond)

	if !verifyCalled {
		return fmt.Errorf("VerifyPeerCertificate not called")
	}
	return nil
}

func testTLS13() error {
	config := &tls.Config{
		Certificates: []tls.Certificate{localhostCert},
		MinVersion:   tls.VersionTLS13,
		MaxVersion:   tls.VersionTLS13,
	}

	listener, err := tls.Listen("tcp", "127.0.0.1:0", config)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, 1)
		conn.Read(buf)
	}()

	clientConfig := &tls.Config{
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS13,
		MaxVersion:         tls.VersionTLS13,
	}

	conn, err := tls.Dial("tcp", listener.Addr().String(), clientConfig)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()

	conn.Write([]byte("x"))
	time.Sleep(50 * time.Millisecond)

	cs := conn.ConnectionState()
	if cs.Version != tls.VersionTLS13 {
		return fmt.Errorf("version=%x, want TLS 1.3", cs.Version)
	}
	return nil
}
