package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestSequences(t *testing.T) {
	const s = " a,,b, "
	predicate := func(r rune) bool { return r == ',' }
	if !slices.Equal(slices.Collect(strings.SplitSeq(s, ",")),
		strings.Split(s, ",")) ||
		!slices.Equal(slices.Collect(strings.SplitAfterSeq(s, ",")),
			strings.SplitAfter(s, ",")) ||
		!slices.Equal(slices.Collect(strings.FieldsSeq(s)),
			strings.Fields(s)) ||
		!slices.Equal(slices.Collect(strings.FieldsFuncSeq(s, predicate)),
			strings.FieldsFunc(s, predicate)) {
		t.Fatal("eager and lazy values differ")
	}
	if !slices.Equal(slices.Collect(strings.Lines("a\nb")),
		[]string{"a\n", "b"}) ||
		len(slices.Collect(strings.Lines(""))) != 0 {
		t.Fatal("line boundaries")
	}
	input := []byte("a,b")
	for v := range bytes.SplitSeq(input, []byte(",")) {
		v[0] = 'A'
		break
	}
	if string(input) != "A,b" {
		t.Fatal("expected borrowed subslice")
	}
	lines := strings.Lines("a\nb")
	first, again := slices.Collect(lines), slices.Collect(lines)
	if len(first) != 2 || len(again) != 0 {
		t.Fatalf("two passes over Lines: %q, %q", first, again)
	}
}
