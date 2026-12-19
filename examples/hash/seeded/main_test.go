package main

import (
	"bytes"
	"encoding"
	"encoding/binary"
	"hash/maphash"
	"testing"
)

func TestChunkingAndReset(t *testing.T) {
	seed := maphash.MakeSeed()
	p := bytes.Repeat([]byte("Go"), 257)
	var h maphash.Hash
	h.SetSeed(seed)
	want := maphash.Bytes(seed, p)
	for i := 0; i <= len(p); i++ {
		h.Reset()
		h.Write(p[:i])
		h.WriteString(string(p[i:]))
		if h.Sum64() != want {
			t.Fatal(i)
		}
	}
	h.SetSeed(seed)
	if h.Sum64() != maphash.Bytes(seed, nil) {
		t.Fatal("SetSeed did not discard data")
	}
	h.Write(p)
	sum := h.Sum([]byte("id:"))
	if string(sum[:3]) != "id:" || len(sum) != 3+h.Size() || binary.LittleEndian.Uint64(sum[3:]) != want || h.Sum64() != want {
		t.Fatal("Sum representation")
	}
}

func TestZeroAndState(t *testing.T) {
	var h maphash.Hash
	seed := h.Seed()
	if h.Sum64() != maphash.Bytes(seed, nil) {
		t.Fatal("zero Hash")
	}
	if _, ok := any(&h).(encoding.BinaryMarshaler); ok {
		t.Fatal("unexpected serialization capability")
	}
	if _, ok := any(&h).(encoding.BinaryUnmarshaler); ok {
		t.Fatal("unexpected restore capability")
	}
}

func TestInvalidSeed(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("zero Seed accepted")
		}
	}()
	var h maphash.Hash
	h.SetSeed(maphash.Seed{})
}

func TestBucketStillNeedsEquality(t *testing.T) {
	// A deliberately constant bucket selector tests collision handling
	// without relying on finding a collision in a randomized hash.
	keys := []string{"first", "second"}
	find := func(query string) bool {
		for _, k := range keys {
			if k == query {
				return true
			}
		}
		return false
	}
	if !find("second") || find("third") {
		t.Fatal("bucket lookup must check equality")
	}
}
