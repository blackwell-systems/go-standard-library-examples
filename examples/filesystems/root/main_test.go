package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestRoot(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "inside")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "outside"),
		[]byte("synthetic"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := root.Mkdir("assets", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("assets/a", []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"assets/a", "assets/../assets/a"} {
		got, err := readAsset(dir, name)
		if err != nil || string(got) != "ok" {
			t.Fatal(name, got, err)
		}
	}
	big := make([]byte, maxAsset+1)
	if err := root.WriteFile("assets/big", big, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := readAsset(dir, "assets/big"); err == nil || got != nil {
		t.Fatal("limit", len(got), err)
	}
	for _, name := range []string{"../outside",
		filepath.Join(base, "outside")} {
		var pe *fs.PathError
		if _, err := root.ReadFile(name); !errors.As(err, &pe) {
			t.Fatal("expected path error", name, err)
		}
	}
	child, err := root.OpenRoot("assets")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := child.Close(); err != nil {
			t.Error(err)
		}
	}()
	got, err := fs.ReadFile(child.FS(), "a")
	if err != nil || string(got) != "ok" {
		t.Fatal(got, err)
	}
	if _, ok := root.FS().(fs.ReadLinkFS); !ok {
		t.Fatal("optional read-link capability")
	}
}

func TestRootSymlink(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a"),
		[]byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("a", filepath.Join(dir, "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	got, err := readAsset(dir, "link")
	if err != nil || string(got) != "ok" {
		t.Fatal(got, err)
	}
}

func TestRootVersusDirFS(t *testing.T) {
	base := t.TempDir()
	inside := filepath.Join(base, "inside")
	if err := os.Mkdir(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "outside.txt"),
		[]byte("synthetic"), 0o600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join("..", "outside.txt")
	if err := os.Symlink(target, filepath.Join(inside, "escape")); err != nil {
		t.Skipf("symbolic link unavailable: %v", err)
	}
	root, err := os.OpenRoot(inside)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	var pe *fs.PathError
	if _, err := root.ReadFile("escape"); !errors.As(err, &pe) {
		t.Fatal("expected rooted rejection", err)
	}
	pe = nil
	if _, err := fs.ReadFile(root.FS(), "escape"); !errors.As(err, &pe) {
		t.Fatal("expected rooted view rejection", err)
	}
	got, err := fs.ReadFile(os.DirFS(inside), "escape")
	if err != nil || string(got) != "synthetic" {
		t.Fatal(got, err)
	}
	link, err := root.Readlink("escape")
	if err != nil || filepath.ToSlash(link) != filepath.ToSlash(target) {
		t.Fatal(link, err)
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
