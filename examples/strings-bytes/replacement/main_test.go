package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestReplacement(t *testing.T) {
	a, b := priorities("ab")
	if a != "X" || b != "Yb" {
		t.Fatal(a, b)
	}
	if got := strings.NewReplacer("a", "b", "b", "c").Replace("a"); got != "b" {
		t.Fatal("replacement must not recurse", got)
	}
	dst := &limited{left: 2}
	n, err := deliver(dst, "ab")
	if n != 2 || !errors.Is(err, errDestination) ||
		dst.text.String() != "XY" {
		t.Fatal(n, err, dst.text.String())
	}
	if strings.ReplaceAll("éx", "", "|") != "|é|x|" ||
		strings.Join([]string{"a", "", "b"}, ",") != "a,,b" ||
		strings.Repeat("ab", 0) != "" {
		t.Fatal("construction boundary")
	}
}

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "priority: X Yb\ndelivered: 2 \"XY\" failed=true\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}
