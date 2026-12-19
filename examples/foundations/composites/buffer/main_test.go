package main

import (
	"bytes"
	"testing"
)

func TestBorrowAndCopy(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("head")
	view := b.Bytes()
	owned := make([]byte, len(view))
	copy(owned, view)
	view[0] = 'H'
	if b.String() != "Head" || string(owned) != "head" {
		t.Fatal("mutation did not distinguish view and copy")
	}
	b.Reset()
	b.WriteString("next")
	if b.String() != "next" || string(owned) != "head" {
		t.Fatal("owned bytes changed with buffer reuse")
	}
}
