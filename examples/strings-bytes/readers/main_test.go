package main

import (
	"io"
	"strings"
	"testing"
)

func TestReaderState(t *testing.T) {
	r := strings.NewReader("abcd")
	if off, err := r.Seek(8, io.SeekStart); off != 8 || err != nil ||
		r.Len() != 0 {
		t.Fatal("seek past end", off, err)
	}
	if _, err := r.ReadByte(); err != io.EOF {
		t.Fatal("EOF", err)
	}
	r.Reset("é")
	v, size, err := r.ReadRune()
	if err != nil || v != 'é' || size != 2 || r.UnreadRune() != nil ||
		r.Len() != 2 {
		t.Fatal(v, size, err)
	}
	r.ReadRune()
	if err := r.UnreadByte(); err != nil || r.Len() != 1 {
		t.Fatal("byte within a rune", err, r.Len())
	}
}
