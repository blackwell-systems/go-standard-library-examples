package main

import (
	"slices"
	"testing"
)

func TestSnapshot(t *testing.T) {
	src := []byte{1, 2, 3}
	out := snapshot(src)
	src[0] = 9
	got := <-out
	if !slices.Equal(got, []byte{1, 2, 3}) {
		t.Fatal(got)
	}
	got[1] = 8
	if src[1] != 2 {
		t.Fatal(src)
	}
}

func TestPublish(t *testing.T) {
	for range 100 {
		if got := publish(); got != 42 {
			t.Fatal(got)
		}
	}
}
