package main

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

var failures []string

func check(name string, err error) {
	if err != nil {
		failures = append(failures, fmt.Sprintf("%s: %v", name, err))
		fmt.Printf("FAIL %s: %v\n", name, err)
	}
}

func main() {
	testOnce()
	testMutexRWMutex()
	testCond()
	testSyncMap()
	testChannelClose()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll sync primitive probes PASSED")
}

func testOnce() {
	var once sync.Once
	var count int32
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			once.Do(func() { atomic.AddInt32(&count, 1) })
		}()
	}
	wg.Wait()
	if atomic.LoadInt32(&count) != 1 {
		check("sync.Once", fmt.Errorf("count=%d", count))
		return
	}
	fmt.Println("PASS Once")
}

func testMutexRWMutex() {
	var mu sync.Mutex
	var rw sync.RWMutex
	var n int32
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			n++
			mu.Unlock()
			rw.RLock()
			_ = n
			rw.RUnlock()
		}()
	}
	wg.Wait()
	if n != 100 {
		check("sync.Mutex/RWMutex", fmt.Errorf("n=%d", n))
		return
	}
	fmt.Println("PASS MutexRWMutex")
}

func testCond() {
	mu := &sync.Mutex{}
	cond := sync.NewCond(mu)
	ready := false
	done := make(chan struct{})
	go func() {
		mu.Lock()
		for !ready {
			cond.Wait()
		}
		mu.Unlock()
		close(done)
	}()
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	ready = true
	cond.Signal()
	mu.Unlock()
	select {
	case <-done:
		fmt.Println("PASS Cond")
	case <-time.After(1 * time.Second):
		check("sync.Cond", fmt.Errorf("timeout"))
	}
}

func testSyncMap() {
	var m sync.Map
	for i := 0; i < 100; i++ {
		m.Store(i, i*i)
	}
	count := 0
	m.Range(func(k, v any) bool {
		count++
		return true
	})
	if count != 100 {
		check("sync.Map", fmt.Errorf("count=%d", count))
		return
	}
	fmt.Println("PASS SyncMap")
}

func testChannelClose() {
	ch := make(chan int, 1)
	ch <- 7
	close(ch)
	v, ok := <-ch
	if !ok || v != 7 {
		check("channel.Close/read1", fmt.Errorf("v=%d ok=%v", v, ok))
		return
	}
	v, ok = <-ch
	if ok || v != 0 {
		check("channel.Close/read2", fmt.Errorf("v=%d ok=%v", v, ok))
		return
	}
	fmt.Println("PASS ChannelClose")
}
