package main

import (
	"bytes"
	"iter"
	"maps"
	"os"
	"slices"
	"testing"
)

func TestMapSequences(t *testing.T) {
	m := maps.Collect(iter.Seq2[string, int](entries))
	if !maps.Equal(m, map[string]int{"a": 2, "b": 3}) ||
		!slices.Equal(slices.Sorted(maps.Keys(m)), []string{"a", "b"}) {
		t.Fatal(m)
	}
	dst := map[string]int{"b": 0, "c": 4}
	maps.Insert(dst, iter.Seq2[string, int](entries))
	if !maps.Equal(dst, map[string]int{"a": 2, "b": 3, "c": 4}) {
		t.Fatal(dst)
	}
	if !maps.Equal(maps.Collect(maps.All(dst)), dst) ||
		!slices.Equal(slices.Sorted(maps.Values(dst)), []int{2, 3, 4}) {
		t.Fatal("roundtrip without order dependence")
	}
	calls := 0
	entries(func(string, int) bool { calls++; return false })
	if calls != 1 {
		t.Fatal("yield stop", calls)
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
