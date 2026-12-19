package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestLabels(t *testing.T) {
	first := label("alpha")
	for range 100 {
		if got := label("beta"); got != "service: beta" {
			t.Fatal(got)
		}
	}
	if first != "service: alpha" {
		t.Fatal("returned string changed")
	}
	name := strings.Repeat("x", 8192)
	if got := label(name); got != "service: "+name {
		t.Fatal("large label changed")
	}
	// Correctness must not depend on retaining objects across GC.
	runtime.GC()
	if got := label("after GC"); got != "service: after GC" {
		t.Fatal(got)
	}
}

func TestConcurrentLabels(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			name := fmt.Sprint(i)
			for range 20 {
				if got := label(name); got != "service: "+name {
					t.Errorf("label %q: %q", name, got)
				}
			}
		}()
	}
	wg.Wait()
}
