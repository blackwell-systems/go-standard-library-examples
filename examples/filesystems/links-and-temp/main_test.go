package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestTemporary(t *testing.T) {
	dir := t.TempDir()
	a, err := temporary(dir, []byte("A"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := temporary(dir, []byte("B"))
	if err != nil || a == b {
		t.Fatal(a, b, err)
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(a); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "absent")); err != nil {
		t.Fatal(err)
	}
}

func TestHardLink(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	b := filepath.Join(dir, "b")
	if err := os.WriteFile(a, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(a, b); err != nil {
		t.Skipf("hard link unavailable in temporary filesystem: %v", err)
	}
	first, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.Stat(b)
	if err != nil || !os.SameFile(first, second) {
		t.Fatal(second, err)
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(b)
	if err != nil || string(data) != "data" {
		t.Fatal(data, err)
	}
}

func TestSymbolicLink(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	link := filepath.Join(dir, "link")
	if err := os.WriteFile(a, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("a", link); err != nil {
		t.Skipf("symbolic link unavailable: %v", err)
	}
	name, err := os.Readlink(link)
	if err != nil || name != "a" {
		t.Fatal(name, err)
	}
	info, err := os.Lstat(link)
	if err != nil || info.Mode()&fs.ModeSymlink == 0 {
		t.Fatal(info, err)
	}
	target, err := os.Stat(link)
	if err != nil || !target.Mode().IsRegular() {
		t.Fatal(target, err)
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
