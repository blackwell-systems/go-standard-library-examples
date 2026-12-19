package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestTransfer(t *testing.T) {
	var b bytes.Buffer
	n, err := input(&b)
	if n != 3 || !errors.Is(err, errSource) || b.String() != "abc" {
		t.Fatal(n, err, b.String())
	}
	s := new(sink)
	n, err = output(&b, s)
	if n != 2 || !errors.Is(err, errSink) ||
		string(s.got) != "ab" || b.String() != "c" {
		t.Fatal(n, err, s.got, b.String())
	}
	var dst bytes.Buffer
	n, err = output(&b, &dst)
	if n != 1 || err != nil || dst.String() != "c" || b.Len() != 0 {
		t.Fatal("retry", n, err, dst.String(), b.Len())
	}
	b.WriteString("x\nlast")
	if s, err := b.ReadString('\n'); s != "x\n" || err != nil {
		t.Fatal(s, err)
	}
	if p, err := b.ReadBytes('\n'); string(p) != "last" || err != io.EOF {
		t.Fatal(p, err)
	}
}

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "read: 3 \"abc\" failed=true\nwritten: 2 \"ab\" remaining: \"c\" failed=true\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}
