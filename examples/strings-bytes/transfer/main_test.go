package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

var errSource = errors.New("source failed")

// source returns its data and its error in the same call.
type source struct{}

func (source) Read(p []byte) (int, error) {
	return copy(p, "abc"), errSource
}

func TestTransfer(t *testing.T) {
	var b bytes.Buffer
	n, err := b.ReadFrom(source{})
	if n != 3 || !errors.Is(err, errSource) || b.String() != "abc" {
		t.Fatal(n, err, b.String())
	}
	if n, err = b.WriteTo(&limited{left: 2}); n != 2 ||
		!errors.Is(err, errFull) || b.String() != "c" {
		t.Fatal(n, err, b.String())
	}
	var dst bytes.Buffer
	n, err = b.WriteTo(&dst)
	if n != 1 || err != nil || dst.String() != "c" || b.Len() != 0 {
		t.Fatal("retry", n, err, dst.String(), b.Len())
	}
	b.WriteString("x\nlast")
	if s, err := b.ReadString('\n'); s != "x\n" || err != nil {
		t.Fatal(s, err)
	}
	if p, err := b.ReadBytes('\n'); string(p) != "last" || err != io.EOF {
		t.Fatal(p, err)
	}
}
