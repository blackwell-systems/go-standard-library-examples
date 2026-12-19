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
		[]string{"a\n", "b"}) || count(strings.Lines("")) != 0 {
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
	if firstLine("a\nb") != "a\n" {
		t.Fatal("early stop")
	}
	// Observe the pinned implementation, not a reusable contract.
	seq := strings.SplitSeq("a b c", " ")
	if count(seq) != 3 || count(seq) != 1 {
		t.Fatal("Go 1.27.4 single-use observation changed")
	}
}

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "fresh counts: 3 3\nline: \"one\\n\"\nretained: one source: One two\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}
