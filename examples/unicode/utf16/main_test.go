package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
	"unicode/utf16"
)

func TestUTF16(t *testing.T) {
	for _, r := range []rune{0x10000, 0x1f600, 0x10ffff} {
		hi, lo, got := pair(r)
		if got != r || !utf16.IsSurrogate(hi) || !utf16.IsSurrogate(lo) ||
			utf16.RuneLen(r) != 2 {
			t.Fatal(r, hi, lo, got)
		}
	}
	hi, lo := utf16.EncodeRune('A')
	if hi != 0xfffd || lo != 0xfffd || utf16.RuneLen('A') != 1 ||
		utf16.RuneLen(0xd800) != -1 || utf16.DecodeRune(0xdc00, 0xd800) != 0xfffd {
		t.Fatal("pair-specific operation")
	}
	p, ok := appendScalar([]uint16{'A'}, 0xd800)
	if ok || !slices.Equal(p, []uint16{'A'}) {
		t.Fatal("strict scalar rejection")
	}
	if !slices.Equal(utf16.Decode([]uint16{0xd800, 'A', 0xdc00}),
		[]rune{0xfffd, 'A', 0xfffd}) {
		t.Fatal("unpaired surrogate")
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
