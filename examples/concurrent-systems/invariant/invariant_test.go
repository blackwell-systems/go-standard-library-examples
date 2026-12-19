package invariant

import (
	"sync"
	"sync/atomic"
	"testing"
)

// tag::atomic-check-act[]
type splitStock struct {
	available atomic.Int64
	reserved  atomic.Int64
}

func (s *splitStock) reserveOne(observed, release chan struct{}) bool {
	if s.available.Load() < 1 {
		return false
	}
	observed <- struct{}{}
	<-release
	s.available.Add(-1)
	s.reserved.Add(1)
	return true
}

// end::atomic-check-act[]

// tag::locked-stock[]
type stock struct {
	mu        sync.Mutex
	available int64
	reserved  int64
}

func (s *stock) reserve(n int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n <= 0 || n > s.available {
		return false
	}
	s.available -= n
	s.reserved += n
	return true
}

// end::locked-stock[]

// tag::locked-release[]
func (s *stock) release(n int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n <= 0 || n > s.reserved {
		return false
	}
	s.reserved -= n
	s.available += n
	return true
}

func (s *stock) snapshot() (int64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.available, s.reserved
}

// end::locked-release[]

func TestAtomicCheckAct(t *testing.T) {
	var s splitStock
	s.available.Store(1)
	observed := make(chan struct{}, 2)
	release := make(chan struct{})
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if s.reserveOne(observed, release) {
				accepted.Add(1)
			}
		}()
	}
	<-observed
	<-observed
	close(release)
	wg.Wait()
	if a, r := s.available.Load(), s.reserved.Load(); a != -1 || r != 2 {
		t.Fatalf("negative control = (%d, %d)", a, r)
	}
	if accepted.Load() != 2 {
		t.Fatal("expected both callers to pass the check")
	}
}

func TestLockedTransition(t *testing.T) {
	s := &stock{available: 1}
	start := make(chan struct{})
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if s.reserve(1) {
				accepted.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if a, r := s.snapshot(); a != 0 || r != 1 || accepted.Load() != 1 {
		t.Fatalf("stock = (%d, %d), accepted = %d", a, r, accepted.Load())
	}
	if !s.release(1) {
		t.Fatal("valid release failed")
	}
	if a, r := s.snapshot(); a != 1 || r != 0 {
		t.Fatalf("restored stock = (%d, %d)", a, r)
	}
}

func TestRejectedTransitionsPreserveState(t *testing.T) {
	s := &stock{available: 5}
	if !s.reserve(2) {
		t.Fatal("initial reserve failed")
	}
	for _, n := range []int64{-1, 0, 4, 1<<63 - 1} {
		if s.reserve(n) {
			t.Fatalf("accepted invalid reservation %d", n)
		}
		if a, r := s.snapshot(); a != 3 || r != 2 {
			t.Fatalf("changed stock = (%d, %d)", a, r)
		}
	}
	for _, n := range []int64{-1, 0, 3, 1<<63 - 1} {
		if s.release(n) {
			t.Fatalf("accepted invalid release %d", n)
		}
		if a, r := s.snapshot(); a != 3 || r != 2 {
			t.Fatalf("changed stock = (%d, %d)", a, r)
		}
	}
}

func TestConcurrentSnapshots(t *testing.T) {
	const total = 4
	s := &stock{available: total}
	start := make(chan struct{})
	var wg sync.WaitGroup
	var invalid atomic.Bool
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range 50 {
				if s.reserve(1) && !s.release(1) {
					invalid.Store(true)
				}
				a, r := s.snapshot()
				if a < 0 || r < 0 || a+r != total {
					invalid.Store(true)
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	if a, r := s.snapshot(); a != total || r != 0 || invalid.Load() {
		t.Fatalf("final stock = (%d, %d), invalid = %t", a, r, invalid.Load())
	}
}
