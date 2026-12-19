package main

import (
	"fmt"
	"maps"
	"sync/atomic"
)

// tag::snapshot[]
type snapshot struct {
	limits map[string]int
}

type config struct {
	current atomic.Pointer[snapshot]
}

func (c *config) limit(name string) int {
	if s := c.current.Load(); s != nil {
		return s.limits[name]
	}
	return 0
}

// end::snapshot[]

// tag::update[]
func (c *config) set(name string, limit int) {
	for {
		old := c.current.Load()
		next := &snapshot{limits: make(map[string]int)}
		if old != nil {
			next.limits = maps.Clone(old.limits)
		}
		next.limits[name] = limit
		if c.current.CompareAndSwap(old, next) {
			return
		}
	}
}

// end::update[]

// tag::value[]
func value() {
	var mode atomic.Value
	fmt.Println("unset:", mode.Load() == nil)
	mode.Store("ready")
	fmt.Println("old:", mode.Swap("draining"))
	fmt.Println("stale:", mode.CompareAndSwap("ready", "stopped"))
	fmt.Println("changed:", mode.CompareAndSwap("draining", "stopped"))
	fmt.Println("mode:", mode.Load().(string))
}

// end::value[]

func main() {
	var c config
	c.set("api", 4)
	old := c.current.Load()
	c.set("api", 8)
	fmt.Println("old limit:", old.limits["api"])
	fmt.Println("new limit:", c.limit("api"))
	value()
}
