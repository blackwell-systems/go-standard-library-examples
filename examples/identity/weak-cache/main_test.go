package main

import (
	"bytes"
	"os"
	"runtime"
	"sync"
	"testing"
	"weak"
)

func TestCacheCapacityAndReplacement(t *testing.T) {
	c := newCache(1)
	a := &item{Label: "a"}
	b := &item{Label: "b"}
	defer runtime.KeepAlive(a)
	defer runtime.KeepAlive(b)
	if !c.put("key", a) || c.put("other", b) {
		t.Fatal("capacity")
	}
	if got, ok := c.get("key"); !ok || got != a {
		t.Fatal(got, ok)
	}
	if !c.put("key", b) {
		t.Fatal("replacement failed")
	}
	if got, ok := c.get("key"); !ok || got != b {
		t.Fatal(got, ok)
	}
	if _, ok := c.get("other"); ok || c.put("nil", nil) {
		t.Fatal("unexpected insertion")
	}
}

func TestUnavailableEntryRemoval(t *testing.T) {
	c := newCache(1)
	// Inject an unavailable reference; no GC scheduling dependency.
	c.items["stale"] = weak.Pointer[item]{}
	if got, ok := c.get("stale"); got != nil || ok {
		t.Fatal(got, ok)
	}
	if len(c.items) != 0 {
		t.Fatal("stale metadata retained after lookup")
	}
	c.items["stale"] = weak.Pointer[item]{}
	value := &item{Label: "new"}
	if !c.put("new", value) || len(c.items) != 1 {
		t.Fatal("insertion did not reclaim stale slot")
	}
	if got, ok := c.get("new"); !ok || got != value {
		t.Fatal(got, ok)
	}
	runtime.KeepAlive(value)
}

func TestConcurrentReplacement(t *testing.T) {
	c := newCache(1)
	a := &item{Label: "a"}
	b := &item{Label: "b"}
	defer runtime.KeepAlive(a)
	defer runtime.KeepAlive(b)
	if !c.put("key", a) {
		t.Fatal("initial insertion")
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			if !c.put("key", b) {
				t.Error("replacement rejected")
			}
			if got, ok := c.get("key"); !ok || got != b {
				t.Error("replacement not acquired")
			}
		})
	}
	wg.Wait()
	if len(c.items) != 1 {
		t.Fatal("capacity changed")
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
