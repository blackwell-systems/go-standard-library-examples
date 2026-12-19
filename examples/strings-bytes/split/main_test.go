package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestSplitLimits(t *testing.T) {
	if strings.SplitN("a,b,c", ",", 0) != nil ||
		!slices.Equal(strings.SplitN("a,b,c", ",", 1),
			[]string{"a,b,c"}) ||
		len(strings.SplitN("a,b,c", ",", -1)) != 3 ||
		len(strings.Split("", "")) != 0 ||
		len(strings.Fields(" \t")) != 0 {
		t.Fatal("split limits")
	}
}

func TestSplitCapacity(t *testing.T) {
	fields := bytes.Split([]byte("a,b,c"), []byte(","))
	for i, f := range fields[:len(fields)-1] {
		if len(f) != cap(f) {
			t.Fatalf("field %d: len=%d cap=%d", i, len(f), cap(f))
		}
	}
	s := []byte("a,b,c")
	rest := bytes.SplitN(s[:3], []byte(","), 2)[1]
	if string(append(rest, '!')) != "b!" || string(s) != "a,b!c" {
		t.Fatalf("append to last field: %q", s)
	}
}
