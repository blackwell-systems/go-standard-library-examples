package main

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
)

type deniedFS struct{}

func (deniedFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
}

func TestLookup(t *testing.T) {
	files := fstest.MapFS{"a": {Data: []byte("alpha")}, "empty": {}}
	memory := map[string]string{"a": "alpha", "empty": ""}
	for _, lookup := range []Lookup{fromFS(files), fromMemory(memory)} {
		for name, want := range memory {
			if got, err := lookup(name); err != nil || got != want {
				t.Fatalf("%s: %q, %v", name, got, err)
			}
		}
		_, err := lookup("b")
		var path *fs.PathError
		if !errors.Is(err, ErrMissing) || errors.Is(err, fs.ErrNotExist) ||
			errors.As(err, &path) || errors.Is(err, ErrUnavailable) {
			t.Fatalf("incorrect missing contract: %v", err)
		}
	}
	_, err := fromFS(deniedFS{})("a")
	if !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrMissing) ||
		errors.Is(err, fs.ErrPermission) {
		t.Fatalf("incorrect unavailable contract: %v", err)
	}
}
