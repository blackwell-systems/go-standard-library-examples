package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenFlags(t *testing.T) {
	name := filepath.Join(t.TempDir(), "data")
	if err := createNew(name, []byte("A")); err != nil {
		t.Fatal(err)
	}
	if err := createNew(name, []byte("B")); !errors.Is(err, fs.ErrExist) {
		t.Fatal(err)
	}
	if err := appendData(name, []byte("C")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(name)
	if err != nil || string(got) != "AC" {
		t.Fatal(got, err)
	}
	before, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte("D"), 0o777); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(name)
	if err != nil || before.Mode().Perm() != after.Mode().Perm() {
		t.Fatal(after, err)
	}
	got, err = os.ReadFile(name)
	if err != nil || string(got) != "D" {
		t.Fatal(got, err)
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
