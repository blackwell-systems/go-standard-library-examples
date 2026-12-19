package main

import (
	"container/list"
	"fmt"
	"io"
	"os"
)

// tag::recency[]
type recency struct {
	order list.List
	nodes map[string]*list.Element
}

func newRecency() *recency {
	return &recency{nodes: make(map[string]*list.Element)}
}

func (r *recency) touch(key string) {
	if node, ok := r.nodes[key]; ok {
		r.order.MoveToFront(node)
		return
	}
	r.nodes[key] = r.order.PushFront(key)
}

func (r *recency) evict() (string, bool) {
	node := r.order.Back()
	if node == nil {
		return "", false
	}
	key := node.Value.(string)
	r.order.Remove(node)
	delete(r.nodes, key)
	return key, true
}

// end::recency[]

// tag::traverse[]
func (r *recency) keys() []string {
	var keys []string
	for node := r.order.Front(); node != nil; node = node.Next() {
		keys = append(keys, node.Value.(string))
	}
	return keys
}

// end::traverse[]

func run(w io.Writer) error {
	// tag::recency-use[]
	r := newRecency()
	for _, key := range []string{"A", "B", "A"} {
		r.touch(key)
	}
	fmt.Fprintf(w, "recent first: %v\n", r.keys())
	key, ok := r.evict()
	fmt.Fprintf(w, "evicted: %s %t remaining: %v\n", key, ok, r.keys())
	// end::recency-use[]

	// tag::handles[]
	l := list.New()
	for n := range 4 {
		l.PushBack(n)
	}
	for e := l.Front(); e != nil; {
		next := e.Next()
		if e.Value.(int)%2 == 1 {
			l.Remove(e)
		}
		e = next
	}
	first := l.Front()
	fmt.Fprintf(w, "left: %v %v length: %d\n",
		first.Value, l.Back().Value, l.Len())

	l.Init()
	l.Remove(first)
	fmt.Fprintf(w, "length after using a stale element: %d\n", l.Len())
	// end::handles[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
