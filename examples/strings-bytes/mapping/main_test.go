package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMapping(t *testing.T) {
	if digits("x3٣y") != "3٣" {
		t.Fatal("rune predicate")
	}
	if got := repair([]byte("a\xff\xfeb\uFFFD")); string(got) != "a?b\uFFFD" {
		t.Fatal(got)
	}
	if got := strings.ToValidUTF8("a\xff\xfeb\uFFFD", "?"); got != "a?b\uFFFD" {
		t.Fatal(got)
	}
	if !strings.EqualFold("K", "K") ||
		strings.EqualFold("ß", "ss") ||
		strings.EqualFold("é", "e\u0301") {
		t.Fatal("simple folding, not normalization")
	}
	a, b := upper("i")
	if a != "I" || b != "İ" {
		t.Fatal(a, b)
	}
}

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "digits: 3٣\nrepair: \"a?b�\"\ncase: I İ\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}
