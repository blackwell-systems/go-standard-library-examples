package main

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode"
)

func TestCase(t *testing.T) {
	if !slices.Equal(foldCycle('K'), []rune{'K', 'k', '\u212a'}) ||
		!slices.Equal(foldCycle('1'), []rune{'1'}) {
		t.Fatal("fold orbit")
	}
	a, b := lowerI()
	if a != 'i' || b != '\u0131' ||
		unicode.AzeriCase.ToUpper('i') != '\u0130' {
		t.Fatal("special mappings")
	}
	if unicode.To(unicode.TitleCase, '\u01c6') != '\u01c5' ||
		unicode.ToUpper('\u01c6') != '\u01c4' ||
		unicode.ToTitle('\u01c6') != '\u01c5' {
		t.Fatal("titlecase")
	}
	if strings.EqualFold("\u00e9", "e\u0301") {
		t.Fatal("fold is not normalization")
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
