package main

import (
	"bytes"
	"os"
	"testing"
	"unicode"
)

func TestClassification(t *testing.T) {
	if _, ok := category("not-a-category"); ok {
		t.Fatal("unknown category")
	}
	tab, ok := category("Cased_Letter")
	if !ok || tab != unicode.LC || !unicode.Is(tab, 'a') {
		t.Fatal("cased letter alias")
	}
	if !unicode.Is(unicode.Cn, 0x378) || unicode.Is(unicode.Cn, 'A') {
		t.Fatal("unassigned category")
	}
	if !unicode.Is(unicode.Scripts["Greek"], '\u03a9') ||
		!unicode.Is(unicode.Properties["White_Space"], '\u00a0') {
		t.Fatal("script/property")
	}
	if !unicode.In('A', unicode.Latin, unicode.Greek) ||
		!unicode.IsOneOf([]*unicode.RangeTable{unicode.Latin}, 'A') {
		t.Fatal("set union")
	}
	if unicode.IsDigit('\u00b2') || !unicode.IsNumber('\u00b2') ||
		!unicode.IsMark('\u0301') || asciiDigit('\u0663') {
		t.Fatal("classification versus grammar")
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
