package main

import (
	"testing"
	"unicode/utf16"
)

func TestUTF16(t *testing.T) {
	for _, r := range []rune{0x10000, 0x1f600, 0x10ffff} {
		hi, lo := utf16.EncodeRune(r)
		if utf16.DecodeRune(hi, lo) != r || !utf16.IsSurrogate(hi) ||
			!utf16.IsSurrogate(lo) || utf16.RuneLen(r) != 2 {
			t.Fatal(r, hi, lo)
		}
	}
	if utf16.RuneLen('A') != 1 || utf16.RuneLen(0xd800) != -1 ||
		utf16.DecodeRune(0xdc00, 0xd800) != 0xfffd {
		t.Fatal("pair-specific operation")
	}
}
