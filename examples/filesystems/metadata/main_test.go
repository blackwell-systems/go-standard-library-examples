package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
)

type staleEntry struct {
	fs.DirEntry
}

func (d staleEntry) Info() (fs.FileInfo, error) {
	return nil, &fs.PathError{Op: "stat", Path: d.Name(), Err: fs.ErrNotExist}
}

func TestMetadata(t *testing.T) {
	mode := fs.ModeDir | fs.ModeSetgid | 0o750
	if mode.Perm() != 0o750 || mode.Type() != fs.ModeDir || mode&fs.ModeSetgid == 0 ||
		!mode.IsDir() || mode.IsRegular() {
		t.Fatal(mode)
	}
	source := fstest.MapFS{"a": {Data: []byte("abc"), Mode: 0o640}}
	info, err := fs.Stat(source, "a")
	if err != nil {
		t.Fatal(err)
	}
	entry := fs.FileInfoToDirEntry(info)
	got, err := entry.Info()
	if err != nil || got != info || entry.Type() != 0 {
		t.Fatal(got, err)
	}
	if fs.FileInfoToDirEntry(nil) != nil {
		t.Fatal("nil conversion")
	}
	if _, err := (staleEntry{entry}).Info(); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestStructuredError(t *testing.T) {
	cause := &fs.PathError{Op: "open", Path: "x", Err: fs.ErrNotExist}
	name, ok := missingPath(errors.Join(errors.New("context"), cause))
	if !ok || name != "x" || cause.Unwrap() != fs.ErrNotExist {
		t.Fatal(name, ok)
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
