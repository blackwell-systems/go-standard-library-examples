package main

import (
	"strings"
	"testing"
)

func TestCut(t *testing.T) {
	for _, tc := range []struct {
		input, sep, before, after string
		found                     bool
	}{
		{"name=Go", "=", "name", "Go", true},
		{"a=b=c", "=", "a", "b=c", true},
		{"name", "=", "name", "", false},
		{"", "=", "", "", false},
	} {
		before, after, found := strings.Cut(tc.input, tc.sep)
		if before != tc.before || after != tc.after || found != tc.found {
			t.Errorf("Cut(%q, %q) = %q, %q, %t", tc.input, tc.sep, before, after, found)
		}
	}
}
