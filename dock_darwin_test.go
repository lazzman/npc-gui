//go:build darwin

package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestReopenHandlerDispatchAndConcurrency(t *testing.T) {
	t.Cleanup(func() {
		installReopenHandler(nil)
	})

	// Calling with nil handler must be a safe no-op.
	installReopenHandler(nil)
	npcOnAppReopen()

	// Single callback delivery.
	called := make(chan struct{}, 1)
	installReopenHandler(func() {
		select {
		case called <- struct{}{}:
		default:
		}
	})
	npcOnAppReopen()
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("expected npcOnAppReopen to invoke registered handler")
	}

	// Concurrent handler swaps and reopen callbacks must be race-free and deliver every callback.
	const (
		workers = 8
		iters   = 20
		want    = int64(workers * iters)
	)
	var count atomic.Int64
	var delivered sync.WaitGroup
	delivered.Add(int(want))
	installReopenHandler(func() {
		count.Add(1)
		delivered.Done()
	})

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < iters; j++ {
				installReopenHandler(func() {
					count.Add(1)
					delivered.Done()
				})
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < iters; j++ {
				npcOnAppReopen()
			}
		}()
	}
	wg.Wait()

	done := make(chan struct{})
	go func() {
		delivered.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("expected all %d concurrent reopen callbacks to deliver, got %d", want, count.Load())
	}
	if got := count.Load(); got != want {
		t.Fatalf("expected %d reopen callback deliveries, got %d", want, got)
	}
}

func TestTerminateHandlerDispatchAndConcurrency(t *testing.T) {
	t.Cleanup(func() {
		installTerminateHandler(nil)
	})

	// Calling with nil handler and waking without NSApp must be safe no-ops.
	installTerminateHandler(nil)
	npcOnAppTerminate()
	wakeMainLoopForQuit()

	// Single callback delivery.
	called := make(chan struct{}, 1)
	installTerminateHandler(func() {
		select {
		case called <- struct{}{}:
		default:
		}
	})
	npcOnAppTerminate()
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("expected npcOnAppTerminate to invoke registered handler")
	}

	// Concurrent handler swaps and terminate callbacks must be race-free and deliver every callback.
	const (
		workers = 8
		iters   = 20
		want    = int64(workers * iters)
	)
	var count atomic.Int64
	var delivered sync.WaitGroup
	delivered.Add(int(want))
	installTerminateHandler(func() {
		count.Add(1)
		delivered.Done()
	})

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < iters; j++ {
				installTerminateHandler(func() {
					count.Add(1)
					delivered.Done()
				})
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < iters; j++ {
				npcOnAppTerminate()
			}
		}()
	}
	wg.Wait()

	done := make(chan struct{})
	go func() {
		delivered.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("expected all %d concurrent terminate callbacks to deliver, got %d", want, count.Load())
	}
	if got := count.Load(); got != want {
		t.Fatalf("expected %d terminate callback deliveries, got %d", want, got)
	}
}
