package main

import (
	"bytes"
	"io"
	"testing"
)

func TestBuffer(t *testing.T) {
	b := bytes.NewBufferString("abc")
	p, n, err := peek(b)
	if p != "Xbc" || n != 3 || err != io.EOF || b.String() != "Xbc" {
		t.Fatal(p, n, err, b.String())
	}
	q, err := b.Peek(1)
	if err != nil || string(q) != "X" || b.Len() != 3 {
		t.Fatal(q, err)
	}
	if string(b.Next(1)) != "X" || b.Len() != 2 {
		t.Fatal("Next consumes")
	}
	if n, err := commit(b, 42); n != 3 || err != nil ||
		b.String() != "bc42\n" {
		t.Fatal(n, err, b.String())
	}
	b.Truncate(2)
	if b.String() != "bc" {
		t.Fatal("truncate")
	}
	b.Reset()
	if b.Len() != 0 {
		t.Fatal("reset")
	}
}

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "peek: \"Xbc\" len=3 eof=true\nnext: \"X\" rest: \"bc\"\ncommitted: \"bc42\\n\"\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}
