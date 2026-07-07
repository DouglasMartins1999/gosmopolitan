// Phase 13 probe: syscall.Uname on GOOS=cosmo over Darwin host.
//
// Validates the Darwin-host fallback used by dependencies that query the OS
// version during init, such as gosnowflake in the squix dependency graph.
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

func trimField(field []byte) string {
	n := 0
	for n < len(field) && field[n] != 0 {
		n++
	}
	return string(field[:n])
}

func main() {
	var uts syscall.Utsname
	err := syscall.Uname(&uts)
	checkf("uname/call", err == nil, "got err=%v", err)
	if err == nil {
		sysname := trimField(uts.Sysname[:])
		nodename := trimField(uts.Nodename[:])
		release := trimField(uts.Release[:])
		version := trimField(uts.Version[:])
		machine := trimField(uts.Machine[:])

		checkf("uname/sysname", sysname != "", "got empty sysname")
		checkf("uname/nodename", nodename != "", "got empty nodename")
		checkf("uname/release", release != "", "got empty release")
		checkf("uname/version", version != "", "got empty version")
		checkf("uname/machine", machine != "", "got empty machine")

		checkf("uname/sysname_host", sysname == "Darwin" || sysname == "Linux" || sysname == "Windows", "got sysname=%q want Darwin, Linux, or Windows", sysname)
	}

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll uname probes PASSED")
}
