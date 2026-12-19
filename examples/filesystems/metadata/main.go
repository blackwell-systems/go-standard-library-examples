package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"testing/fstest"
)

// tag::classify-path-error[]
func missingPath(err error) (string, bool) {
	var pe *fs.PathError
	if errors.Is(err, fs.ErrNotExist) && errors.As(err, &pe) {
		return pe.Path, true
	}
	return "", false
}

// end::classify-path-error[]

type staleEntry struct {
	fs.DirEntry
}

func (d staleEntry) Info() (fs.FileInfo, error) {
	return nil, &fs.PathError{Op: "stat", Path: d.Name(), Err: fs.ErrNotExist}
}

func run(w io.Writer) error {
	mode := fs.ModeDir | 0o750
	if _, err := fmt.Fprintf(w, "directory=%t regular=%t permissions=%03o\n",
		mode.IsDir(), mode.IsRegular(), mode.Perm()); err != nil {
		return err
	}
	source := fstest.MapFS{"a": {Data: []byte("abc"), Mode: 0o640}}
	info, err := fs.Stat(source, "a")
	if err != nil {
		return err
	}
	entry := fs.FileInfoToDirEntry(info)
	if _, err := fmt.Fprintf(w, "%s type=%s size=%d\n",
		entry.Name(), entry.Type(), info.Size()); err != nil {
		return err
	}
	_, err = fs.Stat(source, "missing")
	name, missing := missingPath(err)
	_, err = fmt.Fprintf(w, "missing=%t name=%s\n", missing, name)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
