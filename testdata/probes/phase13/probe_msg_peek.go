// Phase 13 probe: MSG_PEEK exposed and functional on GOOS=cosmo.
//
// Validates the syscall surface needed by projects that compile code paths
// using socket peeks, such as apache/thrift via squix transitive deps.
package main

import (
	"fmt"
	"os"
	"syscall"
)

var failures []string

func checkf(name string, ok bool, format string, args ...any) {
	if ok {
		return
	}
	msg := fmt.Sprintf(format, args...)
	failures = append(failures, fmt.Sprintf("%s: %s", name, msg))
	fmt.Printf("FAIL %s: %s\n", name, msg)
}

func main() {
	checkf("const/value", syscall.MSG_PEEK == 0x2, "got %#x want %#x", syscall.MSG_PEEK, 0x2)

	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	checkf("socketpair/create", err == nil, "got err=%v", err)
	if err == nil {
		defer syscall.Close(fds[0])
		defer syscall.Close(fds[1])

		msg := []byte("peek")
		_, err = syscall.Write(fds[0], msg)
		checkf("socketpair/write", err == nil, "got err=%v", err)

		buf := make([]byte, len(msg))
		n, _, recvErr := syscall.Recvfrom(fds[1], buf, syscall.MSG_PEEK)
		checkf("recvfrom/peek", recvErr == nil, "got err=%v", recvErr)
		checkf("recvfrom/peek_n", n == len(msg), "got n=%d want %d", n, len(msg))
		checkf("recvfrom/peek_data", string(buf[:max(n, 0)]) == string(msg), "got %q want %q", string(buf[:max(n, 0)]), string(msg))

		buf2 := make([]byte, len(msg))
		n2, _, recvErr2 := syscall.Recvfrom(fds[1], buf2, 0)
		checkf("recvfrom/read", recvErr2 == nil, "got err=%v", recvErr2)
		checkf("recvfrom/read_n", n2 == len(msg), "got n=%d want %d", n2, len(msg))
		checkf("recvfrom/read_data", string(buf2[:max(n2, 0)]) == string(msg), "got %q want %q", string(buf2[:max(n2, 0)]), string(msg))
	}

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll MSG_PEEK probes PASSED")
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
