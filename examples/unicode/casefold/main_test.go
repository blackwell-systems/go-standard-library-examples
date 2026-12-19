package main

import (
	"strings"
	"testing"
	"unicode"
)

func TestFolding(t *testing.T) {
	if unicode.Is(unicode.Greek, '\u00b5') ||
		!unicode.Is(unicode.FoldScript["Greek"], '\u00b5') ||
		unicode.FoldScript["Latin"] != nil {
		t.Fatal("fold script")
	}
	if strings.EqualFold("\u00e9", "e\u0301") {
		t.Fatal("fold is not normalization")
	}
}
