package main

import (
	"testing"
	"unicode/utf8"
)

func TestEncoding(t *testing.T) {
	for _, r := range []rune{0, 0x7f, 0x80, 0x7ff, 0x800,
		0xffff, 0x10000, 0x10ffff, utf8.RuneError} {
		p, ok := appendScalar(nil, r)
		got, n := utf8.DecodeRune(p)
		if !ok || got != r || n != utf8.RuneLen(r) || !utf8.Valid(p) {
			t.Fatal(r, got, n)
		}
	}
	if !utf8.RuneStart(0xff) || utf8.Valid([]byte{0xff}) ||
		utf8.RuneStart(0x80) {
		t.Fatal("start is not validation")
	}
}
