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

func run(w io.Writer) error {
	c := newCache(1)
	first := &item{Label: "first"}
	second := &item{Label: "second"}
	defer runtime.KeepAlive(first)
	defer runtime.KeepAlive(second)
	if !c.put("key", first) {
		return fmt.Errorf("initial insertion rejected")
	}
	got, hit := c.get("key")
	_, missing := c.get("absent")
	full := !c.put("other", second)
	if !hit || got == nil {
		return fmt.Errorf("reachable value unavailable")
	}
	if _, err := fmt.Fprintf(w, "hit=%s missing=%t full=%t\n",
		got.Label, !missing, full); err != nil {
		return err
	}
	if !c.put("key", second) {
		return fmt.Errorf("replacement rejected")
	}
	got, hit = c.get("key")
	if !hit || got == nil {
		return fmt.Errorf("replacement unavailable")
	}
	_, err := fmt.Fprintf(w, "replacement=%s\n", got.Label)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
