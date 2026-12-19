package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestBoundaries(t *testing.T) {
	a, b, found := strings.CutLast("a=b=", "=")
	if a != "a=b" || b != "" || !found {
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
	a, b, found = strings.Cut("abc", "")
	if a != "" || b != "abc" || !found {
		t.Fatal("empty separator", a, b, found)
	}
	if rest, found := strings.CutPrefix("abc", ""); rest != "abc" || !found {
		t.Fatal("empty prefix", rest, found)
	}
}
