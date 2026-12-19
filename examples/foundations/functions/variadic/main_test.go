package main

import "testing"

func TestAdjust(t *testing.T) {
	if n, nilSlice := adjust(); n != 0 || !nilSlice {
		t.Fatalf("empty: %d %t", n, nilSlice)
	}
	if n, nilSlice := adjust(2, 4); n != 2 || nilSlice {
		t.Fatalf("individual arguments: %d %t", n, nilSlice)
	}
	values := []int{2, 4}
	if n, nilSlice := adjust(values...); n != 2 || nilSlice || values[0] != 3 {
		t.Fatalf("expanded: %d %t %v", n, nilSlice, values)
	}
	empty := []int{}
	if n, nilSlice := adjust(empty...); n != 0 || nilSlice {
		t.Fatalf("non-nil empty slice: %d %t", n, nilSlice)
	}
}
