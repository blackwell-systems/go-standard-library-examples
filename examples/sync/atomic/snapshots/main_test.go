package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestSnapshotUpdates(t *testing.T) {
	var c config
	if c.limit("missing") != 0 {
		t.Fatal("zero config")
	}
	c.set("original", 1)
	old := c.current.Load()
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			name := fmt.Sprint(i)
			c.set(name, i+1)
			if got := c.limit(name); got != i+1 {
				t.Errorf("limit %q: %d", name, got)
			}
		}()
	}
	wg.Wait()
	if len(c.current.Load().limits) != 33 || len(old.limits) != 1 || old.limits["original"] != 1 {
		t.Fatal("lost update or mutated snapshot")
	}
	for i := range 32 {
		if c.limit(fmt.Sprint(i)) != i+1 {
			t.Fatal("missing update", i)
		}
	}
}

func TestPointerOperations(t *testing.T) {
	var p atomic.Pointer[snapshot]
	a, b := new(snapshot), new(snapshot)
	if p.Load() != nil || !p.CompareAndSwap(nil, a) {
		t.Fatal("initial pointer")
	}
	if p.Swap(b) != a || p.CompareAndSwap(a, b) {
		t.Fatal("swap or stale CAS")
	}
	p.Store(nil)
	if p.Load() != nil {
		t.Fatal("pointer not cleared")
	}
}

func mustPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	f()
}

func TestValueBoundaries(t *testing.T) {
	var v atomic.Value
	if v.Load() != nil || !v.CompareAndSwap(nil, "ready") {
		t.Fatal("first store")
	}
	mustPanic(t, func() { v.Store(nil) })
	mustPanic(t, func() { v.Swap(1) })
	mustPanic(t, func() { v.CompareAndSwap("ready", nil) })
	if v.Load() != "ready" {
		t.Fatal("failed operation changed value")
	}
	var p atomic.Value
	var nilPointer *int
	p.Store(nilPointer)
	if p.Load() == nil || p.Load().(*int) != nil {
		t.Fatal("typed nil distinction lost")
	}
	var slice atomic.Value
	slice.Store([]int{1})
	mustPanic(t, func() { slice.CompareAndSwap([]int{1}, []int{2}) })
}
