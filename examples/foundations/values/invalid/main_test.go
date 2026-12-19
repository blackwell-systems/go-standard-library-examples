package main

import (
	"testing"
	"unicode/utf8"
)

func TestReplacementWidth(t *testing.T) {
	for _, tc := range []struct {
		input string
		width int
		valid bool
	}{{"\xff", 1, false}, {"\uFFFD", 3, true}, {"", 0, true}} {
		r, width := utf8.DecodeRuneInString(tc.input)
		if r != utf8.RuneError || width != tc.width ||
			utf8.ValidString(tc.input) != tc.valid {
			t.Fatalf("decode %q: %U, %d", tc.input, r, width)
		}
	}
}
