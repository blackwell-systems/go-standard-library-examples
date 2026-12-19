package main

import "testing"

func TestFits(t *testing.T) {
	for _, tc := range []struct {
		total, size int
		want        bool
	}{{12, 0, false}, {12, -1, false}, {12, 3, true}, {12, 2, false}} {
		if got := quotientWithin(tc.total, tc.size); got != tc.want {
			t.Fatalf("quotientWithin(%d, %d) = %t", tc.total, tc.size, got)
		}
	}
}
