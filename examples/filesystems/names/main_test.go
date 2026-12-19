package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLogicalNames(t *testing.T) {
	for _, tc := range []struct {
		name  string
		valid bool
	}{
		{".", true}, {"a/b", true}, {"", false},
		{"a//b", false}, {"a/./b", false},
		{"a/../b", false}, {"/a", false},
		{"a/", false}, {"a\\b", true}, {"a:b", true},
		{string([]byte{0xff}), false},
	} {
		got := fs.ValidPath(tc.name)
		if got != tc.valid {
			t.Fatal(tc.name, got)
		}
	}
}

func TestLocalize(t *testing.T) {
	got, err := filepath.Localize("a/b")
	if err != nil || got != filepath.Join("a", "b") ||
		!filepath.IsLocal(got) {
		t.Fatal(got, err)
	}
	if _, err := filepath.Localize("a/../b"); err == nil {
		t.Fatal("cleaning must not precede validation")
	}
	if !fs.ValidPath("a\\b") {
		t.Fatal("backslash is literal in FS grammar")
	}
	_, err = filepath.Localize("a\\b")
	if runtime.GOOS == "windows" && err == nil {
		t.Fatal("backslash cannot represent one Windows component")
	}
	if filepath.IsLocal("../outside") {
		t.Fatal("lexical escape")
	}
	if runtime.GOOS == "windows" {
		if filepath.IsLocal("NUL") || filepath.IsLocal("C:relative") {
			t.Fatal("Windows locality")
		}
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
