package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"testing/fstest"
)

// tag::copy-source[]
func assets() fs.FS {
	return fstest.MapFS{
		"a.txt":     {Data: []byte("A")},
		"sub/b.txt": {Data: []byte("B")},
	}
}

// end::copy-source[]

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-copy-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	// tag::copy-tree[]
	if err := os.CopyFS(dir, assets()); err != nil {
		return err
	}
	data, err := fs.ReadFile(os.DirFS(dir), "sub/b.txt")
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "copied: %s\n", data)
	err = os.CopyFS(dir, assets())
	fmt.Fprintf(w, "second copy refused: %t\n",
		errors.Is(err, fs.ErrExist))
	// end::copy-tree[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
