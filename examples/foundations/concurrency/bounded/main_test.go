package main

import "testing"

func TestTotal(t *testing.T) {
	for range 100 {
		if got := total([]int{2, 3, 4, 5}); got != 54 {
			t.Fatal(got)
		}
	}
	if got := total(nil); got != 0 {
		t.Fatal(got)
	}
}
