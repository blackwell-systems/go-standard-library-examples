package main

import (
	"errors"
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

// tag::failing[]
type failing struct{ fstest.MapFS }

func (f failing) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := f.MapFS.ReadDir(name)
	if name == "a" {
		return entries, errors.New("read interrupted")
	}
	return entries, err
}

// end::failing[]

func run(w io.Writer) error {
	err := visitTree(tree(), func(name string) error {
		_, err := fmt.Fprintln(w, name)
		return err
	})
	if err != nil {
		return err
	}
	// tag::failing-use[]
	for _, reply := range []error{nil, fs.SkipDir} {
		fmt.Fprintf(w, "answer %v:\n", reply)
		err := fs.WalkDir(failing{tree()}, "a",
			func(name string, d fs.DirEntry, err error) error {
				fmt.Fprintf(w, "  %s error=%v\n", name, err)
				if err != nil {
					return reply
				}
				return nil
			})
		if err != nil {
			return err
		}
	}
	// end::failing-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
