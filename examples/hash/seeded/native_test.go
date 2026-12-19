package main

import (
	"encoding"
	"hash"
	"hash/maphash"
	"testing"
)

func TestCloneAndComparable(t *testing.T) {
	var h maphash.Hash
	seed := maphash.MakeSeed()
	h.SetSeed(seed)
	h.WriteString("prefix")
	clone, err := h.Clone()
	if err != nil {
		t.Fatal(err)
	}
	h.WriteString("A")
	clone.Write([]byte("B"))
	if h.Sum64() != maphash.String(seed, "prefixA") || clone.(hash.Hash64).Sum64() != maphash.String(seed, "prefixB") {
		t.Fatal("clone independence")
	}
	h.Reset()
	maphash.WriteComparable(&h, 42)
	var equivalent maphash.Hash
	equivalent.SetSeed(seed)
	maphash.WriteComparable(&equivalent, 42)
	if h.Sum64() != equivalent.Sum64() {
		t.Fatal("comparable encoding")
	}
	if _, ok := any(&h).(encoding.BinaryAppender); ok {
		t.Fatal("unexpected state appender")
	}
}
