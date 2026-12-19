package main

import (
	"fmt"
	"sync"
)

// tag::registry[]
type registry struct {
	mu      sync.RWMutex
	entries map[string]string
}

func (r *registry) set(name, value string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.entries == nil {
		r.entries = make(map[string]string)
	}
	r.entries[name] = value
}

func (r *registry) get(name string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.entries[name]
	return value, ok
}

// end::registry[]

// tag::locker[]
func underLock(l sync.Locker, f func()) {
	l.Lock()
	defer l.Unlock()
	f()
}

func (r *registry) count() int {
	var n int
	underLock(r.mu.RLocker(), func() {
		n = len(r.entries)
	})
	return n
}

// end::locker[]

func main() {
	var r registry
	r.set("api", "ready")
	value, ok := r.get("api")
	fmt.Println("lookup:", value, ok)
	fmt.Println("entries:", r.count())
}
