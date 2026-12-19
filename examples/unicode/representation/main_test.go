package main

import (
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestScalars(t *testing.T) {
	if unicode.Version != "17.0.0" {
		t.Fatal("Unicode edition", unicode.Version)
	}
	for _, r := range []rune{-1, 0xd800, 0x110000} {
		if utf8.ValidRune(r) {
			t.Fatal("invalid scalar", r)
		}
	}
	if !utf8.ValidRune(0xfdd0) || !utf8.ValidRune(unicode.MaxRune) {
		t.Fatal("noncharacter is a scalar")
	}
}
