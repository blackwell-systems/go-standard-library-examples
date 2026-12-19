package main

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
)

func TestPartialAndPrefix(t *testing.T) {
	n, a, b, err := partial("7 nope")
	if n != 1 || a != 7 || b != 99 || err == nil {
		t.Fatal(n, a, b, err)
	}
	if n, err := prefix("42tail"); n != 42 || err != nil {
		t.Fatal(n, err)
	}
	r := bufio.NewReader(strings.NewReader("42:body"))
	v, c, err := records(r)
	if v != 42 || c != ':' || err != nil {
		t.Fatal(v, c, err)
	}
}

func TestScanGrammar(t *testing.T) {
	for _, tc := range []struct {
		input, format string
		count         int
		want          string
	}{
		{"éclair", "%2s", 1, "éc"},
		{"ab\r\ncd", "%s\n%s", 2, "ab"},
		{"ab\ncd", "%s %s", 1, "ab"},
	} {
		var a, b string
		args := []any{&a, &b}
		if tc.format == "%2s" {
			args = args[:1]
		}
		n, err := fmt.Sscanf(tc.input, tc.format, args...)
		if n != tc.count || a != tc.want || (err != nil) != (tc.count == 1 && tc.format != "%2s") {
			t.Fatal(tc, n, a, b, err)
		}
	}
	var a, b string
	if n, err := fmt.Sscanln("a b c", &a, &b); n != 2 || err == nil {
		t.Fatal(n, err)
	}
}
