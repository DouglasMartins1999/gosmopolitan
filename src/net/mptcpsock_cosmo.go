//go:build cosmo

package net

import "context"

// Cosmopolitan does not support MPTCP.

func (sd *sysDialer) dialMPTCP(ctx context.Context, laddr, raddr *TCPAddr) (*TCPConn, error) {
	return nil, nil
}

func (sl *sysListener) listenMPTCP(ctx context.Context, laddr *TCPAddr) (*TCPListener, error) {
	return nil, nil
}

func isUsingMultipathTCP(fd *netFD) bool {
	return false
}
