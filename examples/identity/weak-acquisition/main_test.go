package main

import (
	"bytes"
	"os"
	"runtime"
	"testing"
	"weak"
)

func TestNilAndZero(t *testing.T) {
	var zero weak.Pointer[int]
	nilPointer := weak.Make((*int)(nil))
	if zero != nilPointer || zero.Value() != nil {
		t.Fatal("nil and zero differ")
	}
	if _, ok := acquire(zero); ok {
		t.Fatal("absent reference acquired")
	}
}

func TestFieldIdentity(t *testing.T) {
	same, different, value, ok := compareFields()
	if !same || !different || value != 17 || !ok {
		t.Fatal(same, different, value, ok)
	}
}

func TestStrongAcquisition(t *testing.T) {
	p := &pair{First: 17, Second: 23}
	ref := weak.Make(p)
	live := ref.Value()
	runtime.KeepAlive(p)
	if live == nil {
		t.Fatal("reachable object was unavailable")
	}
	p = nil
	runtime.GC()
	if live.First != 17 || ref.Value() != live {
		t.Fatal("strong reference lost")
	}
	runtime.KeepAlive(live)
	// No assertion about when a weak-only object becomes unavailable.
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
