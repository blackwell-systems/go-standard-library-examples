//go:build linux || darwin

package main

import (
	"bytes"
	"os"
	"testing"
)

func TestGolden(t *testing.T) {
	var b bytes.Buffer
	if e := run(&b); e != nil {
		t.Fatal(e)
	}
	w, e := os.ReadFile("stdout.txt")
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(b.Bytes(), w) {
		t.Fatalf("got %q want %q", b.Bytes(), w)
	}
}
