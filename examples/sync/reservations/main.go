package main

import (
	"fmt"
	"sync"
)

// tag::stock[]
type stock struct {
	mu        sync.Mutex
	available int
	reserved  int
}

func (s *stock) reserve(n int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n <= 0 || n > s.available {
		return false
	}
	s.available -= n
	s.reserved += n
	return true
}

// end::stock[]

// tag::split[]
func (s *stock) reserveSplit(n int, ready chan<- struct{},
	proceed <-chan struct{}) bool {
	s.mu.Lock()
	allowed := n > 0 && n <= s.available
	s.mu.Unlock()
	ready <- struct{}{}
	<-proceed
	if !allowed {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.available -= n
	s.reserved += n
	return true
}

// end::split[]

func run(split bool) (accepted, available, reserved int) {
	s := stock{available: 5}
	results := make(chan bool, 2)
	ready := make(chan struct{}, 2)
	proceed := make(chan struct{})
	var workers sync.WaitGroup
	for range 2 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if split {
				results <- s.reserveSplit(4, ready, proceed)
			} else {
				results <- s.reserve(4)
			}
		}()
	}
	if split {
		<-ready
		<-ready
		close(proceed)
	}
	workers.Wait()
	close(results)
	for ok := range results {
		if ok {
			accepted++
		}
	}
	return accepted, s.available, s.reserved
}

func main() {
	a, b, c := run(true)
	fmt.Printf("split: accepted=%d available=%d reserved=%d\n", a, b, c)
	a, b, c = run(false)
	fmt.Printf("locked: accepted=%d available=%d reserved=%d\n", a, b, c)
}
