package main

import (
	"bytes"
	"testing"
)

func TestBuffer(t *testing.T) {
	b := bytes.NewBufferString("bc42\n")
	b.Truncate(2)
	if b.String() != "bc" {
		t.Fatal("truncate")
	}
	b.Reset()
	if b.Len() != 0 || b.Cap() == 0 {
		t.Fatal("reset")
	}
	b = bytes.NewBuffer(make([]byte, 2))
	b.WriteString("x")
	if b.String() != "\x00\x00x" {
		t.Fatalf("%q", b.String())
	}
}
