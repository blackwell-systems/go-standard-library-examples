package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"weak"
)

type item struct {
	Label string
}

type cache struct {
	mu    sync.Mutex
	limit int
	items map[string]weak.Pointer[item]
}

func newCache(limit int) *cache {
	return &cache{limit: limit, items: make(map[string]weak.Pointer[item])}
}

// tag::cache-acquire[]
func (c *cache) get(key string) (*item, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ref, ok := c.items[key]
	if !ok {
		return nil, false
	}
	live := ref.Value()
	if live == nil {
		delete(c.items, key)
		return nil, false
	}
	return live, true
}

// end::cache-acquire[]

// tag::cache-capacity[]
func (c *cache) put(key string, value *item) bool {
	if value == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.items[key]; !exists {
		for k, ref := range c.items {
			if ref.Value() == nil {
				delete(c.items, k)
			}
		}
		if len(c.items) >= c.limit {
			return false
		}
	}
	c.items[key] = weak.Make(value)
	return true
}

// end::cache-capacity[]

func (c *cache) show(w io.Writer, key string) {
	label := "miss"
	if live, ok := c.get(key); ok {
		label = live.Label
	}
	fmt.Fprintf(w, "get %s: %s, entries=%d\n", key, label, len(c.items))
}

func run(w io.Writer) error {
	// tag::cache-use[]
	first := &item{Label: "first"}
	second := &item{Label: "second"}
	c := newCache(1)
	c.put("a", first)
	c.show(w, "a")
	c.show(w, "b")
	fmt.Fprintf(w, "put b: %t\n", c.put("b", second))
	c.put("a", second)
	c.show(w, "a")

	// The zero weak pointer stands for an object that is gone.
	c.items["a"] = weak.Pointer[item]{}
	c.show(w, "a")
	c.items["a"] = weak.Pointer[item]{}
	fmt.Fprintf(w, "put b: %t\n", c.put("b", second))
	c.show(w, "b")
	runtime.KeepAlive(first)
	runtime.KeepAlive(second)
	// end::cache-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
