package main

import (
	"bytes"
	"os"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestRepresentation(t *testing.T) {
	if unicode.Version != "17.0.0" {
		t.Fatal("wrong Unicode edition", unicode.Version)
	}
	for _, r := range []rune{-1, 0xd800, 0x110000} {
		if utf8.ValidRune(r) {
			t.Fatal("invalid scalar", r)
		}
	}
	if !utf8.ValidRune(0xfdd0) || !utf8.ValidRune(unicode.MaxRune) {
		t.Fatal("noncharacter is a scalar")
	}
	b, r, u := measures("e\u0301\U0001f600")
	if b != 7 || r != 3 || u != 4 {
		t.Fatal(b, r, u)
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
