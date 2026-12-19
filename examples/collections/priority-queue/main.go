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

// change requires a live item in q with a current index.
func (q *queue) change(p *item, priority int) {
	p.priority = priority
	heap.Fix(q, p.index)
}

func (q *queue) take() (*item, bool) {
	if q.Len() == 0 {
		return nil, false
	}
	return heap.Pop(q).(*item), true
}

// end::typed-queue[]

func run(w io.Writer) error {
	var q queue
	a := q.add("A", 4)
	q.add("B", 2)
	q.add("C", 2)
	q.change(a, 1)
	var names []string
	for p, ok := q.take(); ok; p, ok = q.take() {
		names = append(names, p.name)
	}
	_, err := fmt.Fprintf(w, "priority order: %v\n", names)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
