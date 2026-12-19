package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// tag::describe[]
func describe(w io.Writer, dir string, names ...string) error {
	data, err := os.Stat(filepath.Join(dir, "data"))
	if err != nil {
		return err
	}
	for _, name := range names {
		path := filepath.Join(dir, name)
		target, err := os.Stat(path)
		if err != nil {
			return err
		}
		entry, err := os.Lstat(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s: size=%d same as data=%t link=%t\n",
			name, target.Size(), os.SameFile(data, target),
			entry.Mode()&fs.ModeSymlink != 0)
	}
	return nil
}

// end::describe[]

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-link-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	// tag::links[]
	data := filepath.Join(dir, "data")
	hard := filepath.Join(dir, "hard")
	soft := filepath.Join(dir, "soft")
	if err := os.WriteFile(data, []byte("abcdef"), 0o600); err != nil {
		return err
	}
	if err := os.Link(data, hard); err != nil {
		return err
	}
	if err := os.Symlink("data", soft); err != nil {
		return err
	}
	if err := os.Truncate(soft, 2); err != nil {
		return err
	}
	if err := describe(w, dir, "data", "hard", "soft"); err != nil {
		return err
	}
	fmt.Fprintln(w, "after renaming another file to soft:")
	other := filepath.Join(dir, "other")
	if err := os.WriteFile(other, []byte("n"), 0o600); err != nil {
		return err
	}
	if err := os.Rename(other, soft); err != nil {
		return err
	}
	return describe(w, dir, "data", "soft")
	// end::links[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
