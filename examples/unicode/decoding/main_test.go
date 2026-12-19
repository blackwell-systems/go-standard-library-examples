package main

import (
	"bytes"
	"os"
	"testing"
	"unicode/utf8"
)

func TestDecoding(t *testing.T) {
	for _, tc := range []struct {
		s     string
		n     int
		valid bool
		count int
	}{
		{"", 0, true, 0},
		{"\uFFFD", 3, true, 1},
		{"\xff", 1, false, 1},
		{"\xe2\x82", 1, false, 2},
		{"\xc0\x80", 1, false, 2},
		{"\xed\xa0\x80", 1, false, 3},
		{"\xf4\x90\x80\x80", 1, false, 4},
	} {
		p := []byte(tc.s)
		r, n := utf8.DecodeRune(p)
		sr, sn := utf8.DecodeRuneInString(tc.s)
		lr, ln := utf8.DecodeLastRune(p)
		lsr, lsn := utf8.DecodeLastRuneInString(tc.s)
		if r != utf8.RuneError || n != tc.n || sr != r || sn != n ||
			lr != r || ln != n || lsr != lr || lsn != ln ||
			utf8.Valid(p) != tc.valid || utf8.ValidString(tc.s) != tc.valid ||
			utf8.RuneCount(p) != tc.count || utf8.RuneCountInString(tc.s) != tc.count {
			t.Fatalf("unexpected result for % x", p)
		}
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
