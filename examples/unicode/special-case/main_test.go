package main

import (
	"testing"
	"unicode"
)

func TestCase(t *testing.T) {
	if unicode.AzeriCase.ToUpper('i') != '\u0130' {
		t.Fatal("special mappings")
	}
	if unicode.To(unicode.TitleCase, '\u01c6') != '\u01c5' ||
		unicode.ToUpper('\u01c6') != '\u01c4' ||
		unicode.ToTitle('\u01c6') != '\u01c5' ||
		unicode.To(unicode.MaxCase, 'a') != unicode.ReplacementChar {
		t.Fatal("titlecase")
	}
	if unicode.IsUpper('\u01c5') || unicode.IsLower('\u01c5') ||
		!unicode.IsTitle('\u01c5') {
		t.Fatal("titlecase letter")
	}
}
