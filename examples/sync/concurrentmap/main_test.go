package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestConditionalUpdate(t *testing.T) {
	var m sync.Map
	var wins atomic.Int32
	var workers sync.WaitGroup
	m.Store("job", "queued")
	for range 32 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if m.CompareAndSwap("job", "queued", "running") {
				wins.Add(1)
			}
		}()
	}
	workers.Wait()
	if got, ok := m.Load("job"); wins.Load() != 1 || !ok || got != "running" {
		t.Fatalf("wins=%d value=%v present=%t", wins.Load(), got, ok)
	}
	if m.CompareAndDelete("job", "queued") || !m.CompareAndDelete("job", "running") {
		t.Fatal("conditional deletion failed")
	}
}

func TestNilAndMissing(t *testing.T) {
	var m sync.Map
	m.Store("present", nil)
	if got, ok := m.Load("present"); got != nil || !ok {
		t.Fatal("stored nil missing")
	}
	if got, ok := m.Load("absent"); got != nil || ok {
		t.Fatal("missing key reported present")
	}
	if m.CompareAndDelete("absent", nil) {
		t.Fatal("missing key deleted")
	}
}

func TestRangeAllowsMutationAndStop(t *testing.T) {
	var m sync.Map
	m.Store("a", 1)
	m.Store("b", 2)
	calls := 0
	m.Range(func(key, value any) bool {
		calls++
		m.Delete(key)
		return false
	})
	if calls != 1 || len(keys(&m)) != 1 {
		t.Fatal("unexpected early stop or deletion")
	}
	m.Clear()
	if len(keys(&m)) != 0 {
		t.Fatal("clear failed")
	}
}
