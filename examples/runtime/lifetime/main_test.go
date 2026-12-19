package main

import (
	"bytes"
	"errors"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

type resource struct{ data [64]byte }

// TestReach checks that an object stays reachable through KeepAlive.
func TestReach(t *testing.T) {
	p := &resource{}
	var called atomic.Bool
	runtime.SetFinalizer(p, func(*resource) { called.Store(true) })
	runtime.GC()
	before := called.Load()
	runtime.KeepAlive(p)
	runtime.SetFinalizer(p, nil)
	if before {
		t.Fatal("reachable object finalized")
	}
}

// TestReadDuringCollection drops each handle during its last call.
func TestReadDuringCollection(t *testing.T) {
	var files table
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				runtime.GC()
			}
		}
	})
	for range 2000 {
		if text, err := open(&files, "oak").Read(); err != nil || text != "oak" {
			t.Errorf("read %q, %v", text, err)
			break
		}
	}
	close(stop)
	wg.Wait()
}

func TestClose(t *testing.T) {
	var files table
	a, b := open(&files, "oak"), open(&files, "elm")
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); !errors.Is(err, errClosed) {
		t.Fatal(err)
	}
	if _, err := a.Read(); !errors.Is(err, errClosed) {
		t.Fatal(err)
	}
	if text, err := b.Read(); err != nil || text != "elm" {
		t.Fatal(text, err)
	}
	if err := b.Close(); err != nil || files.count() != 0 {
		t.Fatal(err, files.count())
	}
}

func TestPinned(t *testing.T) {
	for _, n := range []int{0, 1, 64} {
		buf := make([]byte, n)
		fill(buf, func(r *request) {
			runtime.GC()
			if r.n != n {
				t.Errorf("length %d, want %d", r.n, n)
			}
		})
	}
	fill(nil, func(*request) {})
	var p runtime.Pinner
	for range 2 {
		x := new(resource)
		p.Pin(x)
		p.Unpin()
		runtime.KeepAlive(x)
	}
}

func TestGolden(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	w, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), w) {
		t.Fatalf("got %q want %q", b.Bytes(), w)
	}
}
