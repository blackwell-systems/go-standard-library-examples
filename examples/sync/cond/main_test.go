package main

import (
	"sync"
	"testing"
)

func TestDrainAfterClose(t *testing.T) {
	q := newQueue()
	q.put("alpha")
	q.put("beta")
	q.close()
	q.close()
	for _, want := range []string{"alpha", "beta"} {
		if got, ok := q.take(); !ok || got != want {
			t.Fatalf("take: %q %t, want %q", got, ok, want)
		}
	}
	if got, ok := q.take(); ok || got != "" || q.put("late") {
		t.Fatal("closed queue accepted an operation")
	}
}

// observedLocker reports each Wait's release of the predicate lock.
// The receiver reacquires the same lock before signalling or closing.
// The queue's other operations use the original mutex directly.
type observedLocker struct {
	*sync.Mutex
	released chan<- struct{}
}

func (l observedLocker) Unlock() {
	l.released <- struct{}{}
	l.Mutex.Unlock()
}

func TestWaitersRecheckAndClose(t *testing.T) {
	q := newQueue()
	released := make(chan struct{}, 4)
	q.ready = sync.NewCond(observedLocker{&q.mu, released})
	results := make(chan bool, 2)
	var workers sync.WaitGroup
	for range 2 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			_, ok := q.take()
			results <- ok
		}()
	}
	<-released
	<-released
	// Notification without changing the predicate must cause another wait.
	q.mu.Lock()
	q.ready.Broadcast()
	q.mu.Unlock()
	<-released
	<-released
	q.close()
	workers.Wait()
	close(results)
	for ok := range results {
		if ok {
			t.Error("empty queue produced an item")
		}
	}
}

func TestSignalAndDrain(t *testing.T) {
	q := newQueue()
	released := make(chan struct{}, 1)
	q.ready = sync.NewCond(observedLocker{&q.mu, released})
	result := make(chan string, 1)
	var worker sync.WaitGroup
	worker.Add(1)
	go func() {
		defer worker.Done()
		item, ok := q.take()
		if !ok {
			t.Error("queue closed before item")
		}
		result <- item
	}()
	<-released
	q.put("signal")
	if got := <-result; got != "signal" {
		t.Fatalf("got %q", got)
	}
	worker.Wait()
	q.close()
}
