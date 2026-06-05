// Phase 11 probe: inotify emulation on Darwin host.
//
// Validates the kqueue-backed inotify emulation used by fsnotify.
// Exercises inotify_init1, inotify_add_watch, inotify_rm_watch, and event delivery
// for file create/modify/delete operations.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var failures []string

func check(name string, err error) {
	if err != nil {
		failures = append(failures, fmt.Sprintf("%s: %v", name, err))
		fmt.Printf("FAIL %s: %v\n", name, err)
	}
}

func normalizeErr(err error) error {
	if errno, ok := err.(syscall.Errno); ok && errno == 0 {
		return nil
	}
	return err
}

func checkf(name string, ok bool, format string, args ...any) {
	if ok {
		return
	}
	msg := fmt.Sprintf(format, args...)
	failures = append(failures, fmt.Sprintf("%s: %s", name, msg))
	fmt.Printf("FAIL %s: %s\n", name, msg)
}

// inotifyInit1 creates an inotify instance via raw syscall.
func inotifyInit1(flags int) (int, error) {
	r1, _, errno := syscall.RawSyscall(
		uintptr(syscall.SYS_INOTIFY_INIT1),
		uintptr(flags), 0, 0,
	)
	if err := normalizeErr(errno); err != nil {
		return -1, err
	}
	return int(r1), nil
}

// inotifyAddWatch adds a watch via raw syscall.
func inotifyAddWatch(fd int, pathname string, mask uint32) (int, error) {
	p, err := syscall.BytePtrFromString(pathname)
	if err != nil {
		return -1, err
	}
	r1, _, errno := syscall.RawSyscall(
		uintptr(syscall.SYS_INOTIFY_ADD_WATCH),
		uintptr(fd),
		uintptr(unsafe.Pointer(p)),
		uintptr(mask),
	)
	if err := normalizeErr(errno); err != nil {
		return -1, err
	}
	return int(r1), nil
}

// inotifyRmWatch removes a watch via raw syscall.
func inotifyRmWatch(fd int, wd uint32) (int, error) {
	r1, _, errno := syscall.RawSyscall(
		uintptr(syscall.SYS_INOTIFY_RM_WATCH),
		uintptr(fd),
		uintptr(wd), 0,
	)
	if err := normalizeErr(errno); err != nil {
		return -1, err
	}
	return int(r1), nil
}

func readWithDeadline(fd int, buf []byte, timeout time.Duration) (int, error) {
	deadline := time.Now().Add(timeout)
	for {
		n, err := syscall.Read(fd, buf)
		err = normalizeErr(err)
		if n > 0 || err == nil {
			return n, err
		}
		if err != syscall.EAGAIN {
			return n, err
		}
		if time.Now().After(deadline) {
			return n, err
		}
		time.Sleep(25 * time.Millisecond)
	}
}

type parsedEvent struct {
	wd   int32
	mask uint32
	name string
}

func parseEvents(buf []byte, n int) ([]parsedEvent, error) {
	var events []parsedEvent
	for offset := 0; offset <= n-int(syscall.SizeofInotifyEvent); {
		wd := *(*int32)(unsafe.Pointer(&buf[offset]))
		mask := *(*uint32)(unsafe.Pointer(&buf[offset+4]))
		nameLen := *(*uint32)(unsafe.Pointer(&buf[offset+12]))
		eventEnd := offset + int(syscall.SizeofInotifyEvent) + int(nameLen)
		if eventEnd > n {
			return nil, fmt.Errorf("event extends beyond buffer at offset=%d len=%d total=%d", offset, nameLen, n)
		}
		name := ""
		if nameLen > 0 {
			nameBytes := buf[offset+int(syscall.SizeofInotifyEvent) : eventEnd]
			name = strings.TrimRight(string(nameBytes), "\x00")
		}
		events = append(events, parsedEvent{wd: wd, mask: mask, name: name})
		offset = eventEnd
	}
	return events, nil
}

func hasEvent(events []parsedEvent, wantName string, wantMask uint32) bool {
	for _, event := range events {
		if event.name == wantName && event.mask&wantMask != 0 {
			return true
		}
	}
	return false
}

func main() {
	testInotifyBasic()
	testInotifyFraming()
	testInotifyMultipleEvents()
	testInotifyRmWatch()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll inotify emulation probes PASSED")
}

func testInotifyBasic() {
	fd, err := inotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)
	check("InotifyInit1/create", err)
	if fd < 0 {
		return
	}
	defer syscall.Close(fd)
	checkf("InotifyInit1/fd", fd > 2, "got fd=%d", fd)

	dir := tDir("basic")
	wd, err := inotifyAddWatch(fd, dir, syscall.IN_CREATE)
	check("InotifyAddWatch/dir", err)
	checkf("InotifyAddWatch/wd", wd > 0, "got wd=%d", wd)

	testFile := filepath.Join(dir, "test.txt")
	os.WriteFile(testFile, []byte("hello"), 0644)
	buf := make([]byte, 4096)
	n, readErr := readWithDeadline(fd, buf, 2*time.Second)
	checkf("InotifyRead/bytes", n > 0, "got n=%d err=%v", n, readErr)

	if n >= syscall.SizeofInotifyEvent {
		events, err := parseEvents(buf, n)
		check("InotifyRead/parse", err)
		checkf("InotifyRead/eventCount", len(events) >= 1, "got %d events", len(events))
		checkf("InotifyRead/createEvent", hasEvent(events, "test.txt", syscall.IN_CREATE), "missing IN_CREATE for test.txt: %+v", events)
	}
}

func testInotifyFraming() {
	fd, err := inotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)
	check("Framing/init", err)
	if fd < 0 {
		return
	}
	defer syscall.Close(fd)

	dir := tDir("framing")
	_, err = inotifyAddWatch(fd, dir, syscall.IN_CREATE)
	check("Framing/addWatch", err)

	for i := 0; i < 3; i++ {
		f := filepath.Join(dir, fmt.Sprintf("file%d.txt", i))
		os.WriteFile(f, []byte("data"), 0644)
	}
	buf := make([]byte, 4096)
	n, readErr := readWithDeadline(fd, buf, 2*time.Second)
	checkf("Framing/readBytes", n > 0, "got n=%d", n)
	check("Framing/read", readErr)

	events, err := parseEvents(buf, n)
	check("Framing/parse", err)
	checkf("Framing/eventCount", len(events) >= 3, "got %d events, want >=3", len(events))
	for i := 0; i < 3; i++ {
		name := fmt.Sprintf("file%d.txt", i)
		checkf("Framing/createEvent/"+name, hasEvent(events, name, syscall.IN_CREATE), "missing IN_CREATE for %s: %+v", name, events)
	}
}

func testInotifyMultipleEvents() {
	fd, err := inotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)
	check("MultiEvents/init", err)
	if fd < 0 {
		return
	}
	defer syscall.Close(fd)

	dir := tDir("multi")
	_, err = inotifyAddWatch(fd, dir, syscall.IN_CREATE|syscall.IN_MODIFY)
	check("MultiEvents/addWatch", err)

	f := filepath.Join(dir, "multi.txt")
	os.WriteFile(f, []byte("v1"), 0644)

	buf := make([]byte, 8192)
	n, readErr := readWithDeadline(fd, buf, 2*time.Second)
	checkf("MultiEvents/createReadBytes", n > 0, "got n=%d", n)
	check("MultiEvents/createRead", readErr)
	events, err := parseEvents(buf, n)
	check("MultiEvents/createParse", err)
	checkf("MultiEvents/createEvent", hasEvent(events, "multi.txt", syscall.IN_CREATE), "missing IN_CREATE for multi.txt: %+v", events)

	time.Sleep(150 * time.Millisecond)
	os.WriteFile(f, []byte("v2-expanded"), 0644)

	n, readErr = readWithDeadline(fd, buf, 2*time.Second)
	checkf("MultiEvents/modifyReadBytes", n > 0, "got n=%d", n)
	check("MultiEvents/modifyRead", readErr)
	events, err = parseEvents(buf, n)
	check("MultiEvents/modifyParse", err)
	checkf("MultiEvents/modifyEvent", hasEvent(events, "multi.txt", syscall.IN_MODIFY), "missing IN_MODIFY for multi.txt: %+v", events)
}

func testInotifyRmWatch() {
	fd, err := inotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)
	check("RmWatch/init", err)
	if fd < 0 {
		return
	}
	defer syscall.Close(fd)

	dir := tDir("rmwatch")
	wd, err := inotifyAddWatch(fd, dir, syscall.IN_CREATE)
	check("RmWatch/addWatch", err)

	ret, err := inotifyRmWatch(fd, uint32(wd))
	check("RmWatch/remove", err)
	checkf("RmWatch/ret", ret >= 0, "got ret=%d", ret)

	buf := make([]byte, 4096)
	n, readErr := readWithDeadline(fd, buf, 2*time.Second)
	checkf("RmWatch/readBytes", n > 0, "got n=%d err=%v", n, readErr)
	events, parseErr := parseEvents(buf, n)
	check("RmWatch/parse", parseErr)
	checkf("RmWatch/ignoredEvent", hasEvent(events, "", syscall.IN_IGNORED), "missing IN_IGNORED event: %+v", events)
}

func tDir(name string) string {
	dir, err := os.MkdirTemp("", fmt.Sprintf("probe_inotify_%s_*", name))
	if err != nil {
		panic(err)
	}
	return dir
}
