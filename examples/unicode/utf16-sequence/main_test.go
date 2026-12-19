package main

import (
	"slices"
	"testing"
	"unicode/utf16"
)

func TestReplacement(t *testing.T) {
	want := []uint16{0xfffd}
	for _, r := range []rune{-1, 0xd800, 0x110000} {
		if !slices.Equal(utf16.Encode([]rune{r}), want) ||
			!slices.Equal(utf16.AppendRune(nil, r), want) {
			t.Fatalf("%x", r)
		}
	}
}
