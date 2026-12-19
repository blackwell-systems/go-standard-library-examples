package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type partialDirectory struct {
	fs.File
	entry fs.DirEntry
	err   error
}

func (d partialDirectory) ReadDir(int) ([]fs.DirEntry, error) {
	return []fs.DirEntry{d.entry}, d.err
}

func TestPartialDirectory(t *testing.T) {
	info, err := os.Stat(".")
	if err != nil {
		t.Fatal(err)
	}
	entry := fs.FileInfoToDirEntry(info)
	broken := errors.New("directory read failed")
	count := 0
	err = scan(partialDirectory{entry: entry, err: broken}, 2,
		func(fs.DirEntry) error {
			count++
			return nil
		})
	if !errors.Is(err, broken) || count != 1 {
		t.Fatal(err, count)
	}
}

func TestHostDirectory(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"z", "a", "m"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	first, err := f.ReadDir(1)
	if err != nil || len(first) != 1 {
		t.Fatal(first, err)
	}
	rest, err := f.ReadDir(0)
	if err != nil || len(rest) != 2 {
		t.Fatal(rest, err)
	}
	all := append(names(first), names(rest)...)
	slices.Sort(all)
	if !slices.Equal(all, []string{"a", "m", "z"}) {
		t.Fatal(all)
	}
	entries, err := f.ReadDir(1)
	if err != io.EOF || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	entries, err = os.ReadDir(dir)
	if err != nil || !slices.Equal(names(entries), all) {
		t.Fatal(entries, err)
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
