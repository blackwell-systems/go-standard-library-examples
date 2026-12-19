package main

import (
	"testing"
	"unicode"
)

func TestTables(t *testing.T) {
	name := unicode.CategoryAliases["Cased_Letter"]
	if unicode.Categories[name] != unicode.LC || !unicode.Is(unicode.LC, 'a') {
		t.Fatal("cased letter alias")
	}
	if !unicode.Is(unicode.Cn, 0x378) || unicode.Is(unicode.Cn, 'A') {
		t.Fatal("unassigned category")
	}
	if !unicode.Is(unicode.Cs, 0xd800) {
		t.Fatal("surrogate category")
	}
	if !unicode.Is(unicode.Scripts["Greek"], '\u03a9') ||
		!unicode.Is(unicode.Properties["White_Space"], '\u00a0') {
		t.Fatal("script/property")
	}
	if !unicode.In('A', unicode.Latin, unicode.Greek) ||
		!unicode.IsOneOf([]*unicode.RangeTable{unicode.Latin}, 'A') {
		t.Fatal("set union")
	}
}
