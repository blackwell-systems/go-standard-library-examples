package main

import (
	"bytes"
	"os"
	"runtime"
	"testing"
)

func TestReach(t *testing.T) {
	if b, called := reach(); b != 'o' || called {
		t.Fatal("reachable finalizer")
	}
}
func TestPinned(t *testing.T) {
	if pinned() != 'k' {
		t.Fatal("pin")
	}
	var p runtime.Pinner
	for i := 0; i < 2; i++ {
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
