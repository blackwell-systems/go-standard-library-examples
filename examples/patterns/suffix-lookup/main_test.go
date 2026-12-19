package main

import (
	"bytes"
	"index/suffixarray"
	"os"
	"slices"
	"testing"
)

func TestLookup(t *testing.T) {
	source := []byte("banana")
	idx := suffixarray.New(slices.Clone(source))
	source[0] = 'X'
	if string(idx.Bytes()) != "banana" {
		t.Fatal("owned snapshot")
	}
	positions := idx.Lookup([]byte("ana"), -1)
	slices.Sort(positions)
	if !slices.Equal(positions, []int{1, 3}) {
		t.Fatal(positions)
	}
	one := idx.Lookup([]byte("ana"), 1)
	if len(one) != 1 || !slices.Contains(positions, one[0]) {
		t.Fatal(one)
	}
	if idx.Lookup(nil, -1) != nil || idx.Lookup([]byte("ana"), 0) != nil {
		t.Fatal("empty query or zero limit")
	}
}

func TestRetainedStorage(t *testing.T) {
	// Pinned observation without mutating a live index.
	source := []byte("banana")
	idx := suffixarray.New(source)
	if &idx.Bytes()[0] != &source[0] {
		t.Fatal("pinned retained storage changed")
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
