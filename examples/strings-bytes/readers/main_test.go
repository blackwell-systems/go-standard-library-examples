package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestReaderState(t *testing.T) {
	r := strings.NewReader("abcd")
	p, b, n, err := independent(r)
	if err != nil || p != "cd" || b != 'a' || n != 3 || r.Size() != 4 {
		t.Fatal(p, b, n, err)
	}
	if off, err := r.Seek(8, io.SeekStart); off != 8 || err != nil ||
		r.Len() != 0 {
		t.Fatal("seek past end", off, err)
	}
	if _, err := r.ReadByte(); err != io.EOF {
		t.Fatal("EOF", err)
	}
	r.Reset("é")
	v, size, err := r.ReadRune()
	if err != nil || v != 'é' || size != 2 || r.UnreadRune() != nil {
		t.Fatal(v, size, err)
	}
	if r.Len() != 2 {
		t.Fatal("unread cursor")
	}
	if b, err := mutable([]byte("abc")); b != 'X' || err != nil {
		t.Fatal(b, err)
	}
}

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "at: cd next: a remaining: 3 size: 4\nmutable: X\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}
