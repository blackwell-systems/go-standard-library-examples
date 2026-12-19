package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestRootedStage(t *testing.T) {
	parent := t.TempDir()
	tree := map[string]node{"dir": {directory: true}, "dir/oak": {body: []byte("oak")}}
	dir, err := materialize(parent, tree)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	}()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	body, err := root.ReadFile("dir/oak")
	if err != nil || string(body) != "oak" {
		t.Fatalf("%q %v", body, err)
	}
	info, err := root.Stat("dir")
	if err != nil || !info.IsDir() {
		t.Fatalf("directory: %v %v", info, err)
	}
	info, err = root.Stat("dir/oak")
	if err != nil || !info.Mode().IsRegular() {
		t.Fatalf("file: %v %v", info, err)
	}
}

func TestExclusive(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "oak"), []byte("old"), 0600); err != nil {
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
	entries, err := plan(map[string]node{"oak": {body: []byte("new")}})
	if err != nil {
		t.Fatal(err)
	}
	if err := populate(root, entries); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("exclusive: %v", err)
	}
	body, err := root.ReadFile("oak")
	if err != nil || string(body) != "old" {
		t.Fatalf("changed: %q %v", body, err)
	}
}

func TestInvalidBeforeStage(t *testing.T) {
	parent := t.TempDir()
	dir, err := materialize(parent, map[string]node{"con": {}})
	if dir != "" || !errors.Is(err, errName) {
		t.Fatalf("%q %v", dir, err)
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 0 {
		t.Fatalf("invalid stage: %v %v", entries, err)
	}
}

func TestRun(t *testing.T) {
	var out bytes.Buffer
	if err := run(&out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "staged dir/oak=oak\n" {
		t.Fatalf("%q", out.String())
	}
}
