package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestRegistry(t *testing.T) {
	var r registry
	if _, ok := r.get("missing"); ok || r.count() != 0 {
		t.Fatal("zero registry is not empty")
	}
	var workers sync.WaitGroup
	for i := range 20 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			key := fmt.Sprint(i)
			r.set(key, key)
			if value, ok := r.get(key); !ok || value != key {
				t.Errorf("lookup %q: %q %t", key, value, ok)
			}
			_ = r.count()
		}()
	}
	workers.Wait()
	if r.count() != 20 {
		t.Fatal("missing entries")
	}
}

// An unsuccessful try need not establish that a lock was held.
func TestTryLocks(t *testing.T) {
	var m sync.Mutex
	if m.TryLock() {
		m.Unlock()
	}
	m.Lock()
	if m.TryLock() {
		m.Unlock()
		t.Fatal("acquired held mutex")
	}
	m.Unlock()
	var rw sync.RWMutex
	rw.RLock()
	if rw.TryLock() {
		rw.Unlock()
		t.Fatal("writer acquired during read lock")
	}
	rw.RUnlock()
	if rw.TryLock() {
		rw.Unlock()
	}
	rw.Lock()
	if rw.TryRLock() {
		rw.RUnlock()
		rw.Unlock()
		t.Fatal("reader acquired during write lock")
	}
	rw.Unlock()
	if rw.TryRLock() {
		rw.RUnlock()
	}
}
