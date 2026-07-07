// Phase 12 probe: runtime fixes that made charmbracelet/crush work on
// GOOS=cosmo on the Darwin host.
//
// The probe intentionally validates only stable, externally observable
// behavior. It avoids assumptions about private details of the epoll
// emulation or transient process states that vary across targets.
package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

var failures []string

const (
	epollCtlAdd = 1
	epollCtlDel = 2
	epollCtlMod = 3
	epollIn     = 0x001
	epollPri    = 0x002
)

type epollEvent struct {
	Events uint32
	Data   [8]byte
}

func check(name string, err error) {
	if err != nil {
		failures = append(failures, fmt.Sprintf("%s: %v", name, err))
		fmt.Printf("FAIL %s: %v\n", name, err)
	}
}

func checkf(name string, ok bool, format string, args ...any) {
	if ok {
		return
	}
	msg := fmt.Sprintf(format, args...)
	failures = append(failures, fmt.Sprintf("%s: %s", name, msg))
	fmt.Printf("FAIL %s: %s\n", name, msg)
}

func normalizeErr(err error) error {
	if errno, ok := err.(syscall.Errno); ok && errno == 0 {
		return nil
	}
	return err
}

func supportsEpollProbe() bool {
	return runtime.GOOS == "cosmo"
}

func hostKernelIsLinux() bool {
	var uts syscall.Utsname
	if err := syscall.Uname(&uts); err != nil {
		return false
	}
	return uts.Sysname[0] == 'L'
}

func epollEventFDOffset() int {
	if runtime.GOARCH == "arm64" && hostKernelIsLinux() {
		return 4
	}
	return 0
}

func epollEventSize() int {
	if runtime.GOARCH == "arm64" && hostKernelIsLinux() {
		return 16
	}
	return 12
}

func makeEpollEvent(events uint32, fd int32) epollEvent {
	var ev epollEvent
	ev.Events = events
	binary.LittleEndian.PutUint32(ev.Data[epollEventFDOffset():], uint32(fd))
	return ev
}

func (ev epollEvent) fd() int32 {
	return int32(binary.LittleEndian.Uint32(ev.Data[epollEventFDOffset():]))
}

func makePipe() (int, int, error) {
	var p [2]int
	if err := syscall.Pipe(p[:]); err != nil {
		return -1, -1, err
	}
	return p[0], p[1], nil
}

func mustWrite(fd int, data []byte) error {
	_, err := syscall.Write(fd, data)
	return err
}

func waitForFile(path string, want string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(path)
		if err == nil && string(data) == want {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	data, err := os.ReadFile(path)
	return fmt.Errorf("got %q err=%v", string(data), err)
}

func startSleepingShell(setpgid bool, pgid int) (*exec.Cmd, error) {
	cmd := exec.Command(os.Args[0], "helper-sleep", "2")
	if setpgid || pgid != 0 {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: setpgid, Pgid: pgid}
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

func waitForPgid(pid, want int, timeout time.Duration) (int, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		pgid, err := syscall.Getpgid(pid)
		if err == nil {
			if want == 0 || pgid == want {
				return pgid, nil
			}
		}
		lastErr = err
		time.Sleep(20 * time.Millisecond)
	}
	if lastErr != nil {
		return 0, lastErr
	}
	return 0, fmt.Errorf("pgid did not converge to %d in %v", want, timeout)
}

func main() {
	if runHelperMode() {
		return
	}

	testEpollEmptyTimeout()
	testEpollPreArmedEvent()
	testEpollDelayedEvent()
	testEpollMultipleFDs()
	testEpollAddDelMod()
	testEpollPwaitBasic()
	testSetpgidCreatesNewGroup()
	testSetpgidPgidZero()
	testSetpgidPgidOverride()
	testSetpgidNoGroupByDefault()
	testSetpgidGroupSignal()
	testKillSelfSIGCONT()
	testKillChildSIGKILL()
	testKillGroupSIGUSR1()
	testKillRejectsBadPGID()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll runtime-fixes probes PASSED")
}

func runHelperMode() bool {
	if len(os.Args) < 2 {
		return false
	}
	switch os.Args[1] {
	case "helper-sleep":
		d := time.Second
		if len(os.Args) >= 3 {
			if n, err := strconv.Atoi(os.Args[2]); err == nil && n > 0 {
				d = time.Duration(n) * time.Second
			}
		}
		time.Sleep(d)
		return true
	case "helper-usr1-marker":
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr, "helper-usr1-marker requires marker path")
			os.Exit(2)
		}
		runUSR1MarkerHelper(os.Args[2])
		return true
	default:
		return false
	}
}

func runUSR1MarkerHelper(marker string) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGUSR1)
	defer signal.Stop(ch)
	for {
		sig := <-ch
		if sig == syscall.SIGUSR1 {
			if err := os.WriteFile(marker, []byte("got\n"), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			os.Exit(0)
		}
	}
}

func epollCreate1Raw(flags int) (int, error) {
	if !supportsEpollProbe() {
		return -1, fmt.Errorf("epoll probe unsupported on GOOS=%s", runtime.GOOS)
	}
	r1, _, errno := syscall.RawSyscall(
		uintptr(syscall.SYS_EPOLL_CREATE1), uintptr(flags), 0, 0,
	)
	if err := normalizeErr(errno); err != nil {
		return -1, err
	}
	return int(r1), nil
}

func epollCtlRaw(epfd, op, fd int, ev *epollEvent) error {
	if !supportsEpollProbe() {
		return fmt.Errorf("epoll probe unsupported on GOOS=%s", runtime.GOOS)
	}
	var p uintptr
	var raw [16]byte
	if ev != nil {
		binary.LittleEndian.PutUint32(raw[0:4], ev.Events)
		copy(raw[4:12], ev.Data[:])
		p = uintptr(unsafe.Pointer(&raw[0]))
	}
	_, _, errno := syscall.RawSyscall6(
		uintptr(syscall.SYS_EPOLL_CTL),
		uintptr(epfd), uintptr(op), uintptr(fd), p, 0, 0,
	)
	return normalizeErr(errno)
}

func epollWaitRaw(epfd int, events []epollEvent, msec int) (int, error) {
	if !supportsEpollProbe() {
		return 0, fmt.Errorf("epoll probe unsupported on GOOS=%s", runtime.GOOS)
	}
	raw := make([]byte, len(events)*epollEventSize())
	r1, _, errno := syscall.RawSyscall6(
		uintptr(syscall.SYS_EPOLL_WAIT),
		uintptr(epfd),
		uintptr(unsafe.Pointer(&raw[0])),
		uintptr(len(events)),
		uintptr(msec), 0, 0,
	)
	if err := normalizeErr(errno); err != nil {
		if err == syscall.EINTR {
			return epollWaitRaw(epfd, events, msec)
		}
		return int(r1), err
	}
	for i := 0; i < int(r1) && i < len(events); i++ {
		off := i * epollEventSize()
		events[i].Events = binary.LittleEndian.Uint32(raw[off : off+4])
		copy(events[i].Data[:], raw[off+4:off+12])
	}
	return int(r1), nil
}

func epollPwaitRaw(epfd int, events []epollEvent, msec int) (int, error) {
	if !supportsEpollProbe() {
		return 0, fmt.Errorf("epoll probe unsupported on GOOS=%s", runtime.GOOS)
	}
	raw := make([]byte, len(events)*epollEventSize())
	r1, _, errno := syscall.RawSyscall6(
		uintptr(syscall.SYS_EPOLL_PWAIT),
		uintptr(epfd),
		uintptr(unsafe.Pointer(&raw[0])),
		uintptr(len(events)),
		uintptr(msec), 0, 0,
	)
	if err := normalizeErr(errno); err != nil {
		if err == syscall.EINTR {
			return epollPwaitRaw(epfd, events, msec)
		}
		return int(r1), err
	}
	for i := 0; i < int(r1) && i < len(events); i++ {
		off := i * epollEventSize()
		events[i].Events = binary.LittleEndian.Uint32(raw[off : off+4])
		copy(events[i].Data[:], raw[off+4:off+12])
	}
	return int(r1), nil
}

func testEpollEmptyTimeout() {
	if !supportsEpollProbe() {
		return
	}
	epfd, err := epollCreate1Raw(0)
	check("EpollEmpty/create", err)
	if epfd < 0 {
		return
	}
	defer syscall.Close(epfd)

	events := make([]epollEvent, 4)
	start := time.Now()
	n, err := epollWaitRaw(epfd, events, 0)
	elapsed := time.Since(start)
	checkf("EpollEmpty/wait", n == 0 && err == nil, "got n=%d err=%v", n, err)
	checkf("EpollEmpty/duration", elapsed < 100*time.Millisecond, "elapsed=%v", elapsed)
}

func testEpollPreArmedEvent() {
	if !supportsEpollProbe() {
		return
	}
	epfd, err := epollCreate1Raw(0)
	check("EpollPreArmed/create", err)
	if epfd < 0 {
		return
	}
	defer syscall.Close(epfd)

	r, w, err := makePipe()
	check("EpollPreArmed/pipe", err)
	if r < 0 {
		return
	}
	defer syscall.Close(r)
	defer syscall.Close(w)

	ev := makeEpollEvent(epollIn, int32(r))
	check("EpollPreArmed/ctlAdd", epollCtlRaw(epfd, epollCtlAdd, r, &ev))
	check("EpollPreArmed/writePre", mustWrite(w, []byte("x")))

	events := make([]epollEvent, 4)
	n, err := epollWaitRaw(epfd, events, 2000)
	checkf("EpollPreArmed/wait", n >= 1 && err == nil, "got n=%d err=%v", n, err)
	if n >= 1 {
		checkf("EpollPreArmed/eventFd", events[0].fd() == int32(r), "got fd=%d want %d", events[0].fd(), r)
		checkf("EpollPreArmed/eventMask", events[0].Events&epollIn != 0, "got mask=0x%x", events[0].Events)
	}
	var buf [1]byte
	_, _ = syscall.Read(r, buf[:])
}

func testEpollDelayedEvent() {
	if !supportsEpollProbe() {
		return
	}
	epfd, err := epollCreate1Raw(0)
	check("EpollDelayed/create", err)
	if epfd < 0 {
		return
	}
	defer syscall.Close(epfd)

	r, w, err := makePipe()
	check("EpollDelayed/pipe", err)
	if r < 0 {
		return
	}
	defer syscall.Close(r)
	defer syscall.Close(w)

	ev := makeEpollEvent(epollIn, int32(r))
	check("EpollDelayed/ctlAdd", epollCtlRaw(epfd, epollCtlAdd, r, &ev))

	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = mustWrite(w, []byte("x"))
	}()

	events := make([]epollEvent, 4)
	start := time.Now()
	n, err := epollWaitRaw(epfd, events, 5000)
	elapsed := time.Since(start)
	checkf("EpollDelayed/wait", n >= 1 && err == nil, "got n=%d err=%v", n, err)
	checkf("EpollDelayed/duration", elapsed > 100*time.Millisecond && elapsed < 4*time.Second, "elapsed=%v", elapsed)
	if n >= 1 {
		checkf("EpollDelayed/eventFd", events[0].fd() == int32(r), "got fd=%d want %d", events[0].fd(), r)
	}
	var buf [1]byte
	_, _ = syscall.Read(r, buf[:])
}

func testEpollMultipleFDs() {
	if !supportsEpollProbe() {
		return
	}
	epfd, err := epollCreate1Raw(0)
	check("EpollMulti/create", err)
	if epfd < 0 {
		return
	}
	defer syscall.Close(epfd)

	r1, w1, err := makePipe()
	check("EpollMulti/pipe1", err)
	if r1 < 0 {
		return
	}
	defer syscall.Close(r1)
	defer syscall.Close(w1)

	r2, w2, err := makePipe()
	check("EpollMulti/pipe2", err)
	if r2 < 0 {
		return
	}
	defer syscall.Close(r2)
	defer syscall.Close(w2)

	ev1 := makeEpollEvent(epollIn, int32(r1))
	ev2 := makeEpollEvent(epollIn, int32(r2))
	check("EpollMulti/ctlAdd1", epollCtlRaw(epfd, epollCtlAdd, r1, &ev1))
	check("EpollMulti/ctlAdd2", epollCtlRaw(epfd, epollCtlAdd, r2, &ev2))
	check("EpollMulti/write1", mustWrite(w1, []byte("a")))
	check("EpollMulti/write2", mustWrite(w2, []byte("b")))

	events := make([]epollEvent, 4)
	n, err := epollWaitRaw(epfd, events, 2000)
	checkf("EpollMulti/wait", n >= 2 && err == nil, "got n=%d err=%v", n, err)
	seen1 := false
	seen2 := false
	for i := 0; i < n; i++ {
		if events[i].fd() == int32(r1) {
			seen1 = true
		}
		if events[i].fd() == int32(r2) {
			seen2 = true
		}
	}
	checkf("EpollMulti/sawPipe1", seen1, "did not observe fd=%d", r1)
	checkf("EpollMulti/sawPipe2", seen2, "did not observe fd=%d", r2)
	var buf [1]byte
	_, _ = syscall.Read(r1, buf[:])
	_, _ = syscall.Read(r2, buf[:])
}

func testEpollAddDelMod() {
	if !supportsEpollProbe() {
		return
	}
	epfd, err := epollCreate1Raw(0)
	check("EpollAddDel/create", err)
	if epfd < 0 {
		return
	}
	defer syscall.Close(epfd)

	r, w, err := makePipe()
	check("EpollAddDel/pipe", err)
	if r < 0 {
		return
	}
	defer syscall.Close(r)
	defer syscall.Close(w)

	ev := makeEpollEvent(epollIn, int32(r))
	check("EpollAddDel/ctlAdd", epollCtlRaw(epfd, epollCtlAdd, r, &ev))
	check("EpollAddDel/ctlDel", epollCtlRaw(epfd, epollCtlDel, r, nil))
	check("EpollAddDel/ctlAddAgain", epollCtlRaw(epfd, epollCtlAdd, r, &ev))
	modEv := makeEpollEvent(epollIn|epollPri, int32(r))
	check("EpollAddDel/ctlMod", epollCtlRaw(epfd, epollCtlMod, r, &modEv))
	check("EpollAddDel/write", mustWrite(w, []byte("x")))

	events := make([]epollEvent, 4)
	n, waitErr := epollWaitRaw(epfd, events, 2000)
	checkf("EpollAddDel/wait", n >= 1 && waitErr == nil, "got n=%d err=%v", n, waitErr)
	if n >= 1 {
		checkf("EpollAddDel/eventFd", events[0].fd() == int32(r), "got fd=%d want %d", events[0].fd(), r)
		checkf("EpollAddDel/eventMask", events[0].Events&epollIn != 0, "got mask=0x%x", events[0].Events)
	}
	var buf [1]byte
	_, _ = syscall.Read(r, buf[:])
}

func testEpollPwaitBasic() {
	if !supportsEpollProbe() {
		return
	}
	epfd, err := epollCreate1Raw(0)
	check("EpollPwait/create", err)
	if epfd < 0 {
		return
	}
	defer syscall.Close(epfd)

	r, w, err := makePipe()
	check("EpollPwait/pipe", err)
	if r < 0 {
		return
	}
	defer syscall.Close(r)
	defer syscall.Close(w)

	ev := makeEpollEvent(epollIn, int32(r))
	check("EpollPwait/ctlAdd", epollCtlRaw(epfd, epollCtlAdd, r, &ev))
	check("EpollPwait/write", mustWrite(w, []byte("x")))

	events := make([]epollEvent, 4)
	n, waitErr := epollPwaitRaw(epfd, events, 2000)
	checkf("EpollPwait/wait", n >= 1 && waitErr == nil, "got n=%d err=%v", n, waitErr)
	if n >= 1 {
		checkf("EpollPwait/eventFd", events[0].fd() == int32(r), "got fd=%d want %d", events[0].fd(), r)
	}
	var buf [1]byte
	_, _ = syscall.Read(r, buf[:])
}

func testSetpgidCreatesNewGroup() {
	cmd, err := startSleepingShell(true, 0)
	check("SetpgidNewGroup/start", err)
	if cmd == nil || cmd.Process == nil {
		return
	}
	defer cmd.Process.Kill()
	defer cmd.Wait()

	pgid, err := waitForPgid(cmd.Process.Pid, cmd.Process.Pid, 1*time.Second)
	checkf("SetpgidNewGroup/waitPgid", err == nil, "got err=%v", err)
	checkf("SetpgidNewGroup/newGroup", pgid == cmd.Process.Pid, "got pgid=%d want %d", pgid, cmd.Process.Pid)
}

func testSetpgidPgidZero() {
	cmd, err := startSleepingShell(true, 0)
	check("SetpgidPgidZero/start", err)
	if cmd == nil || cmd.Process == nil {
		return
	}
	defer cmd.Process.Kill()
	defer cmd.Wait()

	pgid, err := waitForPgid(cmd.Process.Pid, cmd.Process.Pid, 1*time.Second)
	checkf("SetpgidPgidZero/waitPgid", err == nil, "got err=%v", err)
	checkf("SetpgidPgidZero/matchPid", pgid == cmd.Process.Pid, "got pgid=%d want %d", pgid, cmd.Process.Pid)
}

func testSetpgidPgidOverride() {
	parentPgid := syscall.Getpgrp()
	checkf("SetpgidPgidOverride/getParent", parentPgid > 0, "got parentPgid=%d", parentPgid)

	cmd, err := startSleepingShell(true, parentPgid)
	check("SetpgidPgidOverride/start", err)
	if cmd == nil || cmd.Process == nil {
		return
	}
	defer cmd.Process.Kill()
	defer cmd.Wait()

	pgid, err := waitForPgid(cmd.Process.Pid, parentPgid, 1*time.Second)
	checkf("SetpgidPgidOverride/waitPgid", err == nil, "got err=%v", err)
	checkf("SetpgidPgidOverride/joinedParent", pgid == parentPgid, "got pgid=%d want %d", pgid, parentPgid)
}

func testSetpgidNoGroupByDefault() {
	parentPgid := syscall.Getpgrp()
	checkf("NoSetpgid/getParent", parentPgid > 0, "got parentPgid=%d", parentPgid)

	cmd, err := startSleepingShell(false, 0)
	check("NoSetpgid/start", err)
	if cmd == nil || cmd.Process == nil {
		return
	}
	defer cmd.Process.Kill()
	defer cmd.Wait()

	pgid, err := waitForPgid(cmd.Process.Pid, parentPgid, 1*time.Second)
	checkf("NoSetpgid/waitPgid", err == nil, "got err=%v", err)
	checkf("NoSetpgid/inheritedGroup", pgid == parentPgid, "got pgid=%d want %d", pgid, parentPgid)
}

func testSetpgidGroupSignal() {
	tmpFile, err := os.CreateTemp("", "setpgid-group-signal-*")
	check("SetpgidGroupSignal/tmpfile", err)
	if tmpFile == nil {
		return
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	cmd := exec.Command(os.Args[0], "helper-usr1-marker", tmpFile.Name())
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	check("SetpgidGroupSignal/start", cmd.Start())
	if cmd.Process == nil {
		return
	}

	time.Sleep(200 * time.Millisecond)
	err = syscall.Kill(-cmd.Process.Pid, syscall.SIGUSR1)
	checkf("SetpgidGroupSignal/killPgrp", err == nil, "got err=%v", err)

	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()
	select {
	case err := <-waitDone:
		checkf("SetpgidGroupSignal/wait", err == nil, "got err=%v", err)
	case <-time.After(1 * time.Second):
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		checkf("SetpgidGroupSignal/timedOut", false, "child did not exit in 1s")
		return
	}
	check("SetpgidGroupSignal/marker", waitForFile(tmpFile.Name(), "got\n", 500*time.Millisecond))
}

func testKillSelfSIGCONT() {
	err := syscall.Kill(os.Getpid(), syscall.SIGCONT)
	checkf("SelfSIGCONT/noErr", err == nil, "got err=%v", err)
	time.Sleep(50 * time.Millisecond)
}

func testKillChildSIGKILL() {
	cmd := exec.Command(os.Args[0], "helper-sleep", "30")
	check("KillChild/start", cmd.Start())
	if cmd.Process == nil {
		return
	}
	time.Sleep(100 * time.Millisecond)

	err := syscall.Kill(cmd.Process.Pid, syscall.SIGKILL)
	checkf("KillChild/send", err == nil, "got err=%v", err)

	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()
	select {
	case err := <-waitDone:
		checkf("KillChild/waitErr", err != nil, "got err=%v", err)
		exitErr, ok := err.(*exec.ExitError)
		checkf("KillChild/exitError", ok, "expected *exec.ExitError, got %T", err)
		if ok {
			ws, wsOK := exitErr.Sys().(syscall.WaitStatus)
			checkf("KillChild/waitStatus", wsOK, "expected syscall.WaitStatus, got %T", exitErr.Sys())
			if wsOK {
				checkf("KillChild/signaled", ws.Signaled(), "expected signaled, got %+v", ws)
				checkf("KillChild/sigIsKILL", ws.Signal() == syscall.SIGKILL, "got signal %v", ws.Signal())
			}
		}
	case <-time.After(1 * time.Second):
		_ = cmd.Process.Kill()
		checkf("KillChild/timedOut", false, "child did not die in 1s")
	}
}

func testKillGroupSIGUSR1() {
	tmpFile, err := os.CreateTemp("", "kill-group-*")
	check("KillGroup/tmpfile", err)
	if tmpFile == nil {
		return
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	cmd := exec.Command(os.Args[0], "helper-usr1-marker", tmpFile.Name())
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	check("KillGroup/start", cmd.Start())
	if cmd.Process == nil {
		return
	}

	time.Sleep(200 * time.Millisecond)
	err = syscall.Kill(-cmd.Process.Pid, syscall.SIGUSR1)
	checkf("KillGroup/send", err == nil, "got err=%v", err)

	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()
	select {
	case err := <-waitDone:
		checkf("KillGroup/wait", err == nil, "got err=%v", err)
	case <-time.After(1 * time.Second):
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		checkf("KillGroup/timedOut", false, "child did not exit in 1s")
		return
	}
	check("KillGroup/marker", waitForFile(tmpFile.Name(), "got\n", 500*time.Millisecond))
}

func testKillRejectsBadPGID() {
	err := syscall.Kill(-0x7ffffffd, syscall.SIGCONT)
	checkf("BadPGID/rejected", err != nil, "expected error for non-existent pgrp, got nil")
}
