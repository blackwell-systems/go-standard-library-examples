package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"sync"
	"sync/atomic"
)

// tag::atomic-check-act[]
type splitStock struct {
	available atomic.Int64
	reserved  atomic.Int64
}

func (s *splitStock) reserveOne(checked, proceed chan struct{}) bool {
	if s.available.Load() < 1 {
		return false
	}
	checked <- struct{}{}
	<-proceed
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

func run(w io.Writer) error {
	// tag::use[]
	var split splitStock
	split.available.Store(1)
	checked := make(chan struct{})
	proceed := make(chan struct{})
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { split.reserveOne(checked, proceed) })
	}
	<-checked
	<-checked // both callers have seen one available unit
	close(proceed)
	wg.Wait()
	fmt.Fprintln(w, "separate atomics:",
		split.available.Load(), split.reserved.Load())

	s := &stock{available: 1}
	for range 2 {
		wg.Go(func() { s.reserve(1) })
	}
	wg.Wait()
	available, reserved := s.snapshot()
	fmt.Fprintln(w, "one lock:", available, reserved)
	for _, n := range []int64{0, -1, math.MaxInt64} {
		fmt.Fprintf(w, "release %d: %t\n", n, s.release(n))
	}
	available, reserved = s.snapshot()
	fmt.Fprintln(w, "still:", available, reserved)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
