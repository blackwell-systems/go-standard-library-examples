package main

import (
	"fmt"
	"io"
	"testing"
)

func TestPartial(t *testing.T) {
	a, b := 0, 99
	n, err := fmt.Sscan("7 nope", &a, &b)
	if n != 1 || a != 7 || b != 99 || err == nil || err == io.EOF {
		t.Fatal(n, a, b, err)
	}
	if n, err := fmt.Sscan("7", &a, &b); n != 1 || err != io.EOF {
		t.Fatal(n, err)
	}
}
