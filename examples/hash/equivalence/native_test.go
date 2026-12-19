package main

import (
	"encoding/binary"
	"hash/maphash"
	"strings"
	"testing"
)

type key struct{ region, name string }
type keyHasher struct{}

// tag::equivalence[]
func canonical(k key) key {
	return key{strings.ToLower(k.region), strings.ToLower(k.name)}
}

func (keyHasher) Equal(a, b key) bool {
	return canonical(a) == canonical(b)
}

func (keyHasher) Hash(h *maphash.Hash, k key) {
	k = canonical(k)
	for _, s := range []string{k.region, k.name} {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(s)))
		h.Write(size[:])
		h.WriteString(s)
	}
}

// end::equivalence[]

var _ maphash.Hasher[key] = keyHasher{}

func TestEquivalence(t *testing.T) {
	seed := maphash.MakeSeed()
	f := keyHasher{}
	a, b := key{"US", "Ada"}, key{"us", "ADA"}
	if !f.Equal(a, b) {
		t.Fatal("expected equality")
	}
	var h1, h2 maphash.Hash
	h1.SetSeed(seed)
	h2.SetSeed(seed)
	f.Hash(&h1, a)
	f.Hash(&h2, b)
	if h1.Sum64() != h2.Sum64() {
		t.Fatal("equal keys must hash equally")
	}
	if f.Equal(key{"ab", "c"}, key{"a", "bc"}) {
		t.Fatal("distinct field boundary")
	}
}

func TestComparableHasher(t *testing.T) {
	var f maphash.Hasher[int] = maphash.ComparableHasher[int]{}
	var h maphash.Hash
	seed := maphash.MakeSeed()
	h.SetSeed(seed)
	f.Hash(&h, 42)
	var other maphash.Hash
	other.SetSeed(seed)
	maphash.WriteComparable(&other, 42)
	if !f.Equal(42, 42) || f.Equal(42, 43) || h.Sum64() != other.Sum64() {
		t.Fatal("comparable contract")
	}
}

func TestNonComparableDynamicValue(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("noncomparable dynamic input accepted")
		}
	}()
	var h maphash.Hash
	maphash.WriteComparable[any](&h, []int{1})
}
