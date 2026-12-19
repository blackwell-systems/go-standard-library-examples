package main

import (
	"io/fs"
	"testing"
)

// A name with a backslash is listed under a name that cannot be opened.
func TestBackslash(t *testing.T) {
	r, err := archive(`dir\oak`)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(r, "dir")
	if err != nil || len(entries) != 1 || entries[0].Name() != `dir\oak` {
		t.Fatal(entries, err)
	}
	if _, err := fs.ReadFile(r, `dir/dir\oak`); err == nil {
		t.Fatal("opened the listed name")
	}
	if _, err := fs.ReadFile(r, "dir/oak"); err != nil {
		t.Fatal(err)
	}
}
