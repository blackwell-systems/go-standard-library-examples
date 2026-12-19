package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"testing/fstest"
)

func tree() fstest.MapFS {
	return fstest.MapFS{
		"a/x":    {Data: []byte("X")},
		"skip/y": {Data: []byte("Y")},
		"z":      {Data: []byte("Z")},
	}
}

// tag::walk-policy[]
func visitTree(source fs.FS, visit func(string) error) error {
	return fs.WalkDir(source, ".",
		func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "skip" {
				return fs.SkipDir
			}
			return visit(name)
		})
}

// end::walk-policy[]

func run(w io.Writer) error {
	return visitTree(tree(), func(name string) error {
		_, err := fmt.Fprintln(w, name)
		return err
	})
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
