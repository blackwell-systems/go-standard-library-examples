package main

import (
	"bytes"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestOffsets(t *testing.T) {
	a, b, c := offsets("é界\xff7")
	if a != 2 || b != 5 || c != 6 {
		t.Fatal(a, b, c)
	}
	for _, s := range []string{"\uFFFD\xff", "\xff\uFFFD"} {
		if strings.IndexRune(s, utf8.RuneError) != 0 ||
			bytes.IndexRune([]byte(s), utf8.RuneError) != 0 {
			t.Fatal("replacement match must use byte offset")
		}
	}
	if strings.Index("abc", "") != 0 ||
		strings.LastIndex("abc", "") != 3 ||
		bytes.Count([]byte("é\xff"), nil) != 3 {
		t.Fatal("empty search boundary")
	}
	if bytes.IndexRune([]byte("é界\xff7"), '界') != a ||
		bytes.IndexFunc([]byte("é界\xff7"), unicode.IsDigit) != c {
		t.Fatal("parallel search")
	}
}

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "offsets: 2 5 6\ncount: 2 5\ncompare: -1 true true\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}
