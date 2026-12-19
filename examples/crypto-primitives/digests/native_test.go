//go:build go1.25

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding"
	"hash"
	"testing"
)

func TestCloneAndAppend(t *testing.T) {
	h := sha256.New()
	h.Write([]byte("prefix"))
	state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	app, err := h.(encoding.BinaryAppender).AppendBinary([]byte("id:"))
	if err != nil || string(app[:3]) != "id:" || !bytes.Equal(app[3:], state) {
		t.Fatal("append", err)
	}
	clone, err := h.(hash.Cloner).Clone()
	if err != nil {
		t.Fatal(err)
	}
	h.Write([]byte("A"))
	clone.Write([]byte("B"))
	a, b := sha256.Sum256([]byte("prefixA")), sha256.Sum256([]byte("prefixB"))
	if !bytes.Equal(h.Sum(nil), a[:]) || !bytes.Equal(clone.Sum(nil), b[:]) {
		t.Fatal("clone")
	}
}
