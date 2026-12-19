package main

import (
	"bytes"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestOffsets(t *testing.T) {
	for _, s := range []string{"\uFFFD\xff", "\xff\uFFFD"} {
		if strings.IndexRune(s, utf8.RuneError) != 0 ||
			bytes.IndexRune([]byte(s), utf8.RuneError) != 0 {
			t.Fatal("replacement match must use byte offset")
		}
	}
	if strings.Index("abc", "") != 0 ||
		strings.LastIndex("abc", "") != 3 ||
		strings.IndexAny("abc", "") != -1 ||
		bytes.Count([]byte("é\xff"), nil) != 3 ||
		strings.Count("aaaa", "aa") != 2 ||
		strings.Count("é界\xff7", "") != 5 {
		t.Fatal("empty search boundary")
	}
	if bytes.IndexRune([]byte("é界\xff7"), '界') != 2 ||
		bytes.IndexFunc([]byte("é界\xff7"), unicode.IsDigit) != 6 {
		t.Fatal("parallel search")
	}
}
