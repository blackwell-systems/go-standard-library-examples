//go:build go1.24

package main

import (
	"runtime"
	"sync/atomic"
	"testing"
)

func TestCleanupStop(t *testing.T) {
	p := new(resource)
	called := new(atomic.Bool)
	c := runtime.AddCleanup(p, func(b *atomic.Bool) { b.Store(true) }, called)
	runtime.GC()
	if called.Load() {
		t.Fatal("cleanup while reachable")
	}
	c.Stop()
	runtime.KeepAlive(p)
	// This is a registration/stop control, not a test that GC runs cleanup.
	// No eventual callback or timing expectation is asserted.
}
