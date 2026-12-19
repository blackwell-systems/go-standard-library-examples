package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

// tag::lost-update[]
func increment(split bool) int64 {
	var n atomic.Int64
	ready := make(chan struct{}, 2)
	proceed := make(chan struct{})
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if split {
				old := n.Load()
				ready <- struct{}{}
				<-proceed
				n.Store(old + 1)
			} else {
				n.Add(1)
			}
		}()
	}
	if split {
		<-ready
		<-ready
		close(proceed)
	}
	wg.Wait()
	return n.Load()
}

// end::lost-update[]

func TestLostUpdate(t *testing.T) {
	for range 100 {
		if got := increment(true); got != 1 {
			t.Fatal("split:", got)
		}
		if got := increment(false); got != 2 {
			t.Fatal("add:", got)
		}
	}
}

type integer interface {
	~int32 | ~int64 | ~uint32 | ~uint64 | ~uintptr
}

type operations[T integer] interface {
	Load() T
	Store(T)
	Swap(T) T
	CompareAndSwap(T, T) bool
	Add(T) T
	And(T) T
	Or(T) T
}

func checkInteger[T integer](t *testing.T, n operations[T]) {
	t.Helper()
	if n.Load() != 0 {
		t.Fatal("zero value")
	}
	n.Store(2)
	if n.Add(3) != 5 || n.Swap(8) != 5 ||
		n.CompareAndSwap(5, 9) || !n.CompareAndSwap(8, 9) ||
		n.Or(2) != 9 || n.And(3) != 11 || n.Load() != 3 {
		t.Fatal("unexpected operation result")
	}
}

func TestTypedFamilies(t *testing.T) {
	checkInteger[int32](t, new(atomic.Int32))
	checkInteger[int64](t, new(atomic.Int64))
	checkInteger[uint32](t, new(atomic.Uint32))
	checkInteger[uint64](t, new(atomic.Uint64))
	checkInteger[uintptr](t, new(atomic.Uintptr))
}

func TestOneWinner(t *testing.T) {
	var started atomic.Bool
	var wins atomic.Int32
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if started.CompareAndSwap(false, true) {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 || !started.Load() {
		t.Fatal("expected one winner")
	}
}
