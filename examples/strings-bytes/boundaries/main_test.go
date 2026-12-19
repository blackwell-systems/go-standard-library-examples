package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestBoundaries(t *testing.T) {
	a, b, found := lastCut("a=b=")
	if a != "a=b" || b != "" || !found {
		t.Fatal(a, b, found)
	}
	a, b, found = lastCut("abc")
	if a != "abc" || b != "" || found {
		t.Fatal(a, b, found)
	}
	p, q, ok := bytes.CutLast([]byte("abc"), []byte("="))
	if string(p) != "abc" || q != nil || ok {
		t.Fatal(p, q, ok)
	}
	p, q, ok = bytes.CutLast([]byte("abc"), nil)
	if string(p) != "abc" || len(q) != 0 || !ok {
		t.Fatal("empty separator", p, q, ok)
	}
	s := []byte("a=b=c")
	view, independent := ownership(s)
	view[0] = 'C'
	if string(s) != "a=b=C" || string(independent) != "c" {
		t.Fatal("view versus copy")
	}
	if strings.SplitN("a,b,c", ",", 0) != nil ||
		!slices.Equal(strings.SplitN("a,b,c", ",", 2),
			[]string{"a", "b,c"}) {
		t.Fatal("split limits")
	}
}

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "last: \"a=b\" \"c\" true\nsource: a=b=C copy: c\ntrim: \"\" \"did\"\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}
