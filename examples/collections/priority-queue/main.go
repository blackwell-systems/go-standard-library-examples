package main

import (
	"container/heap"
	"fmt"
	"io"
	"os"
)

// tag::heap-ordering[]
type item struct {
	name     string
	priority int
	index    int
}

type queue []*item

func (q queue) Len() int { return len(q) }

func (q queue) Less(i, j int) bool {
	if q[i].priority == q[j].priority {
		return q[i].name < q[j].name
	}
	return q[i].priority < q[j].priority
}

func (q queue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].index, q[j].index = i, j
}

// end::heap-ordering[]

// tag::heap-storage[]
func (q *queue) Push(x any) {
	p := x.(*item)
	p.index = len(*q)
	*q = append(*q, p)
}

func (q *queue) Pop() any {
	old := *q
	n := len(old) - 1
	p := old[n]
	old[n] = nil
	p.index = -1
	*q = old[:n]
	return p
}

// end::heap-storage[]

// tag::typed-queue[]
func (q *queue) add(name string, priority int) *item {
	p := &item{name: name, priority: priority}
	heap.Push(q, p)
	return p
}

// take returns false if the queue is empty.
func (q *queue) take() (*item, bool) {
	if q.Len() == 0 {
		return nil, false
	}
	return heap.Pop(q).(*item), true
}

// end::typed-queue[]

// tag::repair[]
func (q queue) contains(p *item) bool {
	return p.index >= 0 && p.index < len(q) && q[p.index] == p
}

// change returns false if p is not in the queue.
func (q *queue) change(p *item, priority int) bool {
	if !q.contains(p) {
		return false
	}
	p.priority = priority
	heap.Fix(q, p.index)
	return true
}

// cancel returns false if p is not in the queue.
func (q *queue) cancel(p *item) bool {
	if !q.contains(p) {
		return false
	}
	heap.Remove(q, p.index)
	return true
}

// end::repair[]

func run(w io.Writer) error {
	// tag::queue-use[]
	var q queue
	a := q.add("A", 4)
	q.add("B", 2)
	q.add("C", 2)
	d := q.add("D", 3)
	var stored, taken []string
	for _, p := range q {
		stored = append(stored, p.name)
	}
	fmt.Fprintf(w, "storage order: %v\n", stored)

	fmt.Fprintf(w, "changed: %t canceled: %t\n",
		q.change(a, 1), q.cancel(d))
	for p, ok := q.take(); ok; p, ok = q.take() {
		taken = append(taken, p.name)
	}
	fmt.Fprintf(w, "taken: %v\n", taken)
	fmt.Fprintf(w, "changed after removal: %t\n", q.change(a, 5))
	// end::queue-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
