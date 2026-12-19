package main

import (
	"strings"
	"testing"
)

func TestBuilder(t *testing.T) {
	var b strings.Builder
	b.WriteString("é")
	b.Grow(20)
	if b.Len() != 2 || b.Cap()-b.Len() < 20 {
		t.Fatal("Grow guarantee", b.Len(), b.Cap())
	}
	b.Reset()
	if b.Len() != 0 || b.String() != "" || b.Cap() != 0 {
		t.Fatal("reset", b.Cap())
	}
}
