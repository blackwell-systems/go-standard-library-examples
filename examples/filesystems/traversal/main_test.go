package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"slices"
	"testing"
	"testing/fstest"
)

type brokenTree struct {
	fstest.MapFS
	err error
}

func (b brokenTree) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == "a" {
		return nil, b.err
	}
	return b.MapFS.ReadDir(name)
}

func TestTraversal(t *testing.T) {
	var visited []string
	err := visitTree(tree(), func(name string) error {
		visited = append(visited, name)
		return nil
	})
	if err != nil || !slices.Equal(visited, []string{".", "a", "a/x", "z"}) {
		t.Fatal(visited, err)
	}
	visited = nil
	err = visitTree(tree(), func(name string) error {
		visited = append(visited, name)
		if name == "a/x" {
			return fs.SkipAll
		}
		return nil
	})
	if err != nil || !slices.Equal(visited, []string{".", "a", "a/x"}) {
		t.Fatal(visited, err)
	}
}

func TestWalkErrors(t *testing.T) {
	broken := errors.New("read failed")
	var calls int
	err := fs.WalkDir(brokenTree{MapFS: tree(), err: broken}, ".",
		func(name string, d fs.DirEntry, err error) error {
			if name == "a" {
				calls++
				if calls == 2 && (!errors.Is(err, broken) || d == nil) {
					t.Fatal(d, err)
				}
			}
			return err
		})
	if !errors.Is(err, broken) || calls != 2 {
		t.Fatal(err, calls)
	}
	err = fs.WalkDir(tree(), "missing", func(_ string, d fs.DirEntry, err error) error {
		if d != nil || !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(d, err)
		}
		return err
	})
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if _, err := fs.Glob(tree(), "["); err == nil {
		t.Fatal("bad pattern")
	}
}

func TestSkipFileAndLink(t *testing.T) {
	source := fstest.MapFS{
		"a/x":  {Data: []byte("X")},
		"a/y":  {Data: []byte("Y")},
		"link": {Data: []byte("a"), Mode: fs.ModeSymlink},
		"z":    {Data: []byte("Z")},
	}
	var visited []string
	err := fs.WalkDir(source, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		visited = append(visited, name)
		if name == "link" && (d.Type()&fs.ModeSymlink == 0 || d.IsDir()) {
			t.Fatal("link metadata", d)
		}
		if name == "a/x" {
			return fs.SkipDir
		}
		return nil
	})
	if err != nil || !slices.Equal(visited, []string{".", "a", "a/x", "link", "z"}) {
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
