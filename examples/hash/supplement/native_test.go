//go:build go1.24

package supplement

import (
	"hash/maphash"
	"math"
	"testing"
)

func TestComparableDirect(t *testing.T) {
	type key struct {
		Tenant string
		Amount float64
	}
	seed := maphash.MakeSeed()
	a := key{Tenant: "alpha", Amount: 0}
	b := key{Tenant: "alpha", Amount: math.Copysign(0, -1)}
	if a != b || !math.Signbit(b.Amount) {
		t.Fatal("control must have equal keys with distinct zero signs")
	}
	if maphash.Comparable(seed, a) != maphash.Comparable(seed, b) {
		t.Fatal("equal comparable keys must hash equally with one seed")
	}
	if maphash.Comparable(seed, a) != maphash.Comparable(seed, a) {
		t.Fatal("hash must be repeatable for this key and seed")
	}
}
