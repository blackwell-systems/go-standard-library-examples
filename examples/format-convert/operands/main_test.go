package main

import (
	"testing"
)

func TestRepresentations(t *testing.T) {
	for _, tc := range []struct{ got, want string }{
		{directives(), "oak:0007 oak"},
		{dynamic(), " 12.00"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q; want %q", tc.got, tc.want)
		}
	}
}
