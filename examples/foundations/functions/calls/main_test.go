package main

import "testing"

func TestSplit(t *testing.T) {
	for _, tc := range []struct{ total, width, whole, rest int }{
		{17, 5, 3, 2}, {10, 5, 2, 0}, {0, 5, 0, 0},
	} {
		whole, rest := split(tc.total, tc.width)
		if whole != tc.whole || rest != tc.rest {
			t.Fatalf("split(%d, %d) = %d, %d", tc.total, tc.width, whole, rest)
		}
	}
}

func TestTransform(t *testing.T) {
	if got := transform(3, twice); got != 6 {
		t.Fatalf("got %d, want 6", got)
	}
	if got := transform(3, func(n int) int { return n + 1 }); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
}
