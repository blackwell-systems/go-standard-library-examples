package main

import (
	"bytes"
	"os"
	"slices"
	"sort"
	"testing"
)

func TestEventsStayTogether(t *testing.T) {
	e := events{[]int{3, 1, 3, 2, 1}, []string{"a", "b", "c", "d", "e"}}
	sort.Stable(sort.Reverse(e))
	if !slices.Equal(e.seconds, []int{3, 3, 2, 1, 1}) ||
		!slices.Equal(e.names, []string{"a", "c", "d", "b", "e"}) {
		t.Fatal(e)
	}
	if !sort.IsSorted(sort.Reverse(e)) || sort.IsSorted(e) {
		t.Fatal("IsSorted")
	}
}

func TestGolden(t *testing.T) {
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
