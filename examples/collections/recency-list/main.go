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
	r := newRecency()
	r.touch("A")
	r.touch("B")
	r.touch("A")
	if _, err := fmt.Fprintf(w, "recent first: %v\n", r.keys()); err != nil {
		return err
	}
	key, ok := r.evict()
	_, err := fmt.Fprintf(w, "evicted: %s %t remaining: %v\n",
		key, ok, r.keys())
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
