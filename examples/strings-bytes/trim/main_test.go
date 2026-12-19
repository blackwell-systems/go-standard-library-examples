package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTrim(t *testing.T) {
	if strings.Trim("  x ", "") != "  x " {
		t.Fatal("empty cutset")
	}
	if bytes.TrimSpace([]byte("  ")) != nil ||
		bytes.TrimRight([]byte("  "), " ") == nil {
		t.Fatal("nil results")
	}
}
