package main

import (
	"strings"
	"testing"
)

func TestFoldReplacement(t *testing.T) {
	if !strings.EqualFold("\xff", "\uFFFD") ||
		strings.EqualFold("\u00df", "ss") {
		t.Fatal("folding")
	}
}
