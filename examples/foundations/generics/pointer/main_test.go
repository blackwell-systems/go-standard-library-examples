package main

import "testing"

func TestInitialized(t *testing.T) {
	a := Initialized[Counter](12)
	b := Initialized[Counter](0)
	if a == b || a.N != 12 || b.N != 0 {
		t.Fatalf("unexpected counters: %v %v", a, b)
	}
}
