package main

import (
	"bytes"
	"os"
	"testing"
	"unicode/utf8"
)

func TestEncoding(t *testing.T) {
	for _, r := range []rune{0, 0x7f, 0x80, 0x7ff, 0x800,
		0xffff, 0x10000, 0x10ffff, utf8.RuneError} {
		p := encode(r)
		got, n := utf8.DecodeRune(p)
		if got != r || n != utf8.RuneLen(r) || !utf8.Valid(p) {
			t.Fatal(r, got, n)
		}
	}
	p, ok := appendScalar([]byte("x"), 0xd800)
	if ok || string(p) != "x" {
		t.Fatal("strict rejection")
	}
	p, ok = appendScalar(p, '\u20ac')
	if !ok || string(p) != "x\u20ac" {
		t.Fatal("append result")
	}
	if !utf8.RuneStart(0xff) || utf8.Valid([]byte{0xff}) ||
		utf8.RuneStart(0x80) {
		t.Fatal("start is not validation")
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
