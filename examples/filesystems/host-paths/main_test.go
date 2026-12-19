package main

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPathContracts(t *testing.T) {
	if path.Clean("a//b/../c") != "a/c" || path.Ext("a.tar.gz") != ".gz" {
		t.Fatal("logical path")
	}
	host, err := filepath.Localize("a/b")
	if err != nil || host != filepath.Join("a", "b") {
		t.Fatal(host, err)
	}
	rel, err := filepath.Rel("a", filepath.Join("b", "c"))
	if err != nil || filepath.ToSlash(rel) != "../b/c" ||
		filepath.IsLocal(rel) {
		t.Fatal(rel, err)
	}
	if runtime.GOOS == "windows" {
		if filepath.VolumeName("C:relative") != "C:" ||
			filepath.IsAbs("C:relative") || !filepath.IsAbs("C:\\root") {
			t.Fatal("Windows volume is not absolute by itself")
		}
	} else if filepath.VolumeName("C:relative") != "" {
		t.Fatal("Unix-style paths have no drive volume")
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
