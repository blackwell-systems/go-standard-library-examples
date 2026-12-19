package main

import (
	"fmt"
	"sort"
	"sync"
)

// tag::operations[]
func operations(m *sync.Map) {
	m.Store("api", "starting")
	actual, loaded := m.LoadOrStore("api", "unused")
	fmt.Println("existing:", actual, loaded)
	fmt.Println("transition:",
		m.CompareAndSwap("api", "starting", "ready"))
	old, loaded := m.Swap("api", "draining")
	fmt.Println("previous:", old, loaded)
	fmt.Println("stale delete:",
		m.CompareAndDelete("api", "ready"))
	old, loaded = m.LoadAndDelete("api")
	fmt.Println("removed:", old, loaded)
	_, ok := m.Load("api")
	fmt.Println("present:", ok)
}

// end::operations[]

// tag::range[]
func keys(m *sync.Map) []string {
	var names []string
	m.Range(func(key, value any) bool {
		names = append(names, key.(string))
		return true
	})
	sort.Strings(names)
	return names
}

// end::range[]

// tag::clear[]
func main() {
	var m sync.Map
	operations(&m)
	m.Store("beta", "ready")
	m.Store("alpha", "ready")
	m.Store("temporary", "ready")
	m.Delete("temporary")
	fmt.Println("keys:", keys(&m))
	m.Clear()
	fmt.Println("empty:", len(keys(&m)) == 0)
}

// end::clear[]
