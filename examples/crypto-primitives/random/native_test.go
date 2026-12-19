//go:build go1.24

package main

import (
	"crypto/rand"
	"strings"
	"testing"
)

func TestTextShape(t *testing.T) {
	// Documented entropy minimum; no estimate from sampled output.
	s := rand.Text()
	if len(s) < 26 || strings.IndexFunc(s, func(r rune) bool { return !strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZ234567", r) }) >= 0 {
		t.Fatal("text shape")
	}
}
