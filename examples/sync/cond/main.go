package main

import (
	"fmt"
	"sync"
)

// tag::queue[]
type queue struct {
	mu     sync.Mutex
	ready  *sync.Cond
	items  []string
	closed bool
}

func newQueue() *queue {
	q := &queue{}
	q.ready = sync.NewCond(&q.mu)
	return q
}

// end::queue[]

// tag::put[]
func (q *queue) put(item string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return false
	}
	q.items = append(q.items, item)
	q.ready.Signal()
	return true
}

// end::put[]

// tag::take[]
func (q *queue) take() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 && !q.closed {
		q.ready.Wait()
	}
	if len(q.items) == 0 {
		return "", false
	}
	item := q.items[0]
	q.items[0] = ""
	q.items = q.items[1:]
	return item, true
}

// end::take[]

// tag::close[]
func (q *queue) close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.ready.Broadcast()
}

// end::close[]

func main() {
	q := newQueue()
	var worker sync.WaitGroup
	worker.Add(1)
	go func() {
		defer worker.Done()
		for {
			item, ok := q.take()
			if !ok {
				return
			}
			fmt.Println("received:", item)
		}
	}()
	q.put("alpha")
	q.put("beta")
	q.close()
	worker.Wait()
	fmt.Println("closed:", !q.put("late"))
}
