package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"testing/fstest"
)

// tag::copy-tree[]
func copyAssets(dst string, source fs.FS) error {
	return os.CopyFS(dst, source)
}

// end::copy-tree[]

func assets() fstest.MapFS {
	return fstest.MapFS{
		"a.txt":     {Data: []byte("A")},
		"sub/b.txt": {Data: []byte("B")},
	}
}

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-copy-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	if err := copyAssets(dir, assets()); err != nil {
		return err
	}
	view := os.DirFS(dir)
	data, err := fs.ReadFile(view, "sub/b.txt")
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "copied: %s\n", data); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "second copy exists: %t\n",
		errors.Is(copyAssets(dir, assets()), fs.ErrExist))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
