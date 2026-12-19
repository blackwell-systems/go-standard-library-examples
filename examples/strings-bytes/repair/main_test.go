package main

import (
	"bytes"
	"testing"
)

func TestRepairBytes(t *testing.T) {
	in := []byte("a\xff\xfeb\uFFFD")
	if got := bytes.ToValidUTF8(in, []byte("?")); string(got) != "a?b\uFFFD" {
		t.Fatalf("%+q", got)
	}
}
