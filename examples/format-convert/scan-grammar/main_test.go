package main

import (
	"fmt"
	"testing"
)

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
	var r rune
	if n, err := fmt.Sscanf(" x", "%c", &r); n != 1 || err != nil || r != ' ' {
		t.Fatal(n, err, r)
	}
	var f float64
	if n, err := fmt.Sscanf("0x1.8p1", "%f", &f); n != 1 || err != nil || f != 3 {
		t.Fatal(n, err, f)
	}
	if n, err := fmt.Sscanf("1.5", "%x", &f); n != 0 || err == nil {
		t.Fatal(n, err)
	}
	ok := true
	if n, err := fmt.Sscan("yes", &ok); n != 1 || err != nil || ok {
		t.Fatal(n, err, ok)
	}
}
