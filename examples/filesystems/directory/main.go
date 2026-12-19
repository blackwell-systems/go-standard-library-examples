package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"testing/fstest"
)

func names(entries []fs.DirEntry) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.Name())
	}
	return out
}

// tag::directory-batches[]
func scan(dir fs.ReadDirFile, n int,
	visit func(fs.DirEntry) error) error {
	if n <= 0 {
		return fs.ErrInvalid
	}
	for {
		entries, err := dir.ReadDir(n)
		for _, entry := range entries {
			if visitErr := visit(entry); visitErr != nil {
				if err == io.EOF {
					return visitErr
				}
				return errors.Join(visitErr, err)
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// end::directory-batches[]

func run(w io.Writer) error {
	source := fstest.MapFS{
		"z": {Data: []byte("Z")},
		"a": {Data: []byte("A")},
		"m": {Data: []byte("M")},
	}
	entries, err := fs.ReadDir(source, ".")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "materialized: %v\n", names(entries))
	if err != nil {
		return err
	}
	f, err := source.Open(".")
	if err != nil {
		return err
	}
	dir, ok := f.(fs.ReadDirFile)
	if !ok {
		return errors.Join(fs.ErrInvalid, f.Close())
	}
	var seen []string
	err = scan(dir, 2, func(entry fs.DirEntry) error {
		seen = append(seen, entry.Name())
		return nil
	})
	if err := errors.Join(err, dir.Close()); err != nil {
		return err
	}
	slices.Sort(seen)
	_, err = fmt.Fprintf(w, "batched membership: %v\n", seen)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
