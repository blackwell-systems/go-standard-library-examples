package main

import "testing"

func TestClone(t *testing.T) {
	var nilSamples Samples
	if Clone(nilSamples) != nil {
		t.Fatal("nil slice lost")
	}
	if Clone(Samples{}) == nil {
		t.Fatal("non-nil empty slice lost")
	}
	original := Samples{1, 2}
	var cloned Samples = Clone(original)
	cloned[0] = 9
	if original[0] != 1 {
		t.Fatal("backing arrays shared")
	}
}
