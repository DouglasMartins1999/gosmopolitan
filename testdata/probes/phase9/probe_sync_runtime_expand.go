package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

var failures []string

func fail(name string, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	failures = append(failures, fmt.Sprintf("%s: %s", name, msg))
	fmt.Printf("FAIL %s: %s\n", name, msg)
}

func main() {
	testMutexContention()
	testCondBroadcast()
	testTimerWakeups()
	testSelectTimeout()
	testGoroutineChurn()

	if len(failures) != 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll expanded sync probes PASSED")
}

func testMutexContention() {
	var mu sync.Mutex
	var total int64
	var wg sync.WaitGroup
	workers := 8 * runtime.GOMAXPROCS(0)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 2000; j++ {
				mu.Lock()
				total++
				mu.Unlock()
			}
		}()
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		fail("MutexContention", "timeout waiting for workers")
		return
	}
	want := int64(workers * 2000)
	if total != want {
		fail("MutexContention", "total=%d want=%d", total, want)
		return
	}
	fmt.Println("PASS MutexContention")
}

func testCondBroadcast() {
	mu := &sync.Mutex{}
	cond := sync.NewCond(mu)
	var ready atomic.Int32
	var released atomic.Bool
	var woke atomic.Int32
	const waiters = 32

	done := make(chan struct{})
	for i := 0; i < waiters; i++ {
		go func() {
			mu.Lock()
			ready.Add(1)
			for !released.Load() {
				cond.Wait()
			}
			mu.Unlock()
			if woke.Add(1) == waiters {
				close(done)
			}
		}()
	}

	deadline := time.Now().Add(2 * time.Second)
	for ready.Load() != waiters && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if ready.Load() != waiters {
		fail("CondBroadcast", "only %d/%d waiters became ready", ready.Load(), waiters)
		return
	}
	mu.Lock()
	released.Store(true)
	cond.Broadcast()
	mu.Unlock()
	select {
	case <-done:
		fmt.Println("PASS CondBroadcast")
	case <-time.After(3 * time.Second):
		fail("CondBroadcast", "timeout waiting for broadcast wakeup")
	}
}

func testTimerWakeups() {
	fmt.Println("timer wakeups: after start")
	start := time.Now()
	<-time.After(40 * time.Millisecond)
	fmt.Println("timer wakeups: first timer fired")
	elapsed := time.Since(start)
	if elapsed < 20*time.Millisecond || elapsed > 500*time.Millisecond {
		fail("TimerWakeups", "elapsed=%s", elapsed)
		return
	}
	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()
	ticks := 0
	timeout := time.After(300 * time.Millisecond)
	for ticks < 4 {
		select {
		case <-ticker.C:
			ticks++
			fmt.Printf("timer wakeups: tick %d\n", ticks)
		case <-timeout:
			fail("TimerWakeups", "received %d ticks", ticks)
			return
		}
	}
	fmt.Println("PASS TimerWakeups")
}

func testSelectTimeout() {
	ch := make(chan struct{})
	fmt.Println("select timeout: before select")
	start := time.Now()
	select {
	case <-ch:
		fail("SelectTimeout", "unexpected receive")
		return
	case <-time.After(30 * time.Millisecond):
	}
	elapsed := time.Since(start)
	if elapsed < 15*time.Millisecond || elapsed > 500*time.Millisecond {
		fail("SelectTimeout", "elapsed=%s", elapsed)
		return
	}
	fmt.Println("PASS SelectTimeout")
}

func testGoroutineChurn() {
	const workers = 128
	start := make(chan struct{})
	done := make(chan struct{}, workers)
	for i := 0; i < workers; i++ {
		go func() {
			<-start
			time.Sleep(time.Millisecond)
			done <- struct{}{}
		}()
	}
	close(start)
	for i := 0; i < workers; i++ {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			fail("GoroutineChurn", "timeout waiting worker %d", i)
			return
		}
	}
	fmt.Println("PASS GoroutineChurn")
}
