package main

import (
	"bytes"
	"embed"
	"errors"
	"io/fs"
	"os"
	"slices"
	"testing"
)

func TestEmbeddedAssets(t *testing.T) {
	if message != "hello\n" || string(raw) != message {
		t.Fatal(message, raw)
	}
	view, err := fs.Sub(standard, "assets")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(view, ".")
	if err != nil || len(entries) != 1 || entries[0].Name() != "message.txt" {
		t.Fatal(entries, err)
	}
	entries, err = complete.ReadDir("assets")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, []string{".hidden", "_private", "message.txt"}) {
		t.Fatal(names)
	}
	copyOfView := standard
	data, err := copyOfView.ReadFile("assets/message.txt")
	if err != nil {
		t.Fatal(err)
	}
	data[0] = 'X'
	got, err := load(standard, "assets/message.txt")
	if err != nil || got != message {
		t.Fatal(got, err)
	}
}

func TestZeroFS(t *testing.T) {
	var empty embed.FS
	info, err := fs.Stat(empty, ".")
	if err != nil || !info.IsDir() {
		t.Fatal(info, err)
	}
	entries, err := empty.ReadDir(".")
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	if f, err := empty.Open("missing"); !errors.Is(err, fs.ErrNotExist) {
		if f != nil {
			t.Error(f.Close())
		}
		t.Fatal(err)
	}
	if _, err := empty.ReadFile("missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	var visited []string
	err = fs.WalkDir(empty, ".", func(name string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		visited = append(visited, name)
		return nil
	})
	if err != nil || !slices.Equal(visited, []string{"."}) {
		t.Fatal(visited, err)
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
