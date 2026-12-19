package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestBuilder(t *testing.T) {
	if build([]string{"a", "b"}) != "a:b✓" {
		t.Fatal("build")
	}
	a, b, c := snapshots()
	if a != "one" || b != "one:two" || c != "new" {
		t.Fatal(a, b, c)
	}
	var bld strings.Builder
	bld.WriteString("é")
	bld.Grow(20)
	if bld.Len() != 2 || bld.Cap()-bld.Len() < 20 {
		t.Fatal("Grow guarantee", bld.Len(), bld.Cap())
	}
	bld.Reset()
	if bld.Len() != 0 || bld.String() != "" {
		t.Fatal("reset")
	}
}

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "built: a:b✓\nsnapshots: one one:two new\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}
