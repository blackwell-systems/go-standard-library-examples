package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestCopyAssets(t *testing.T) {
	dir := t.TempDir()
	if err := copyAssets(dir, assets()); err != nil {
		t.Fatal(err)
	}
	view := os.DirFS(dir)
	sub, err := fs.Sub(view, "sub")
	if err != nil {
		t.Fatal(err)
	}
	got, err := fs.ReadFile(sub, "b.txt")
	if err != nil || string(got) != "B" {
		t.Fatal(got, err)
	}
	if err := copyAssets(dir, assets()); !errors.Is(err, fs.ErrExist) {
		t.Fatal(err)
	}
}

func TestCopyPartialEffects(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "b"),
		[]byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	src := fstest.MapFS{
		"a": {Data: []byte("new")},
		"b": {Data: []byte("replace")},
		"c": {Data: []byte("later")},
	}
	if err := copyAssets(dir, src); !errors.Is(err, fs.ErrExist) {
		t.Fatal(err)
	}
	view := os.DirFS(dir)
	for name, want := range map[string]string{"a": "new", "b": "original"} {
		got, err := fs.ReadFile(view, name)
		if err != nil || string(got) != want {
			t.Fatal(name, got, err)
		}
	}
	if _, err := fs.Stat(view, "c"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestCopySymlink(t *testing.T) {
	dir := t.TempDir()
	src := fstest.MapFS{
		"a":    {Data: []byte("target")},
		"link": {Data: []byte("a"), Mode: fs.ModeSymlink},
	}
	if err := os.Symlink("a", filepath.Join(dir, "probe")); err != nil {
		t.Skipf("symbolic link unavailable: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "probe")); err != nil {
		t.Fatal(err)
	}
	if err := copyAssets(dir, src); err != nil {
		t.Fatal(err)
	}
	target, err := os.Readlink(filepath.Join(dir, "link"))
	if err != nil || target != "a" {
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
