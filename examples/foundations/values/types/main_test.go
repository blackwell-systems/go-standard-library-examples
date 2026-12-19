package main

import "testing"

func TestToMilliseconds(t *testing.T) {
	for _, tc := range []struct {
		input Seconds
		want  Milliseconds
	}{{0, 0}, {3, 3000}, {-2, -2000}} {
		if got := toMilliseconds(tc.input); got != tc.want {
			t.Fatalf("toMilliseconds(%d) = %d, want %d", tc.input, got, tc.want)
		}
	}
}
