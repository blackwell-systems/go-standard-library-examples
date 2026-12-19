package main

import (
	"bytes"
	"slices"
	"testing"
)

func TestRunes(t *testing.T) {
	if got := bytes.Runes([]byte("x\xff\u0663")); !slices.Equal(got,
		[]rune{'x', '\uFFFD', '\u0663'}) {
		t.Fatalf("%U", got)
	}
}
