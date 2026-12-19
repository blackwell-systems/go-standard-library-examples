package main

import "testing"

func TestNarrow(t *testing.T) {
	for _, tc := range []struct {
		input uint16
		want  uint8
		ok    bool
	}{{0, 0, true}, {255, 255, true}, {256, 0, false}, {300, 0, false}} {
		got, ok := narrow(tc.input)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("narrow(%d) = %d, %t", tc.input, got, ok)
		}
	}
}
