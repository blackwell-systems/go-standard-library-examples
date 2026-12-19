package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// tag::root-read[]
func readAsset(dir, name string) (data []byte, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, root.Close())
	}()
	return root.ReadFile(name)
}

// end::root-read[]

// tag::root-view[]
func rootAsset(root *os.Root, name string) ([]byte, error) {
	return fs.ReadFile(root.FS(), name)
}

// end::root-view[]

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-root-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, root.Close())
	}()
	if err := root.Mkdir("assets", 0o700); err != nil {
		return err
	}
	if err := root.WriteFile("assets/a", []byte("hello"), 0o600); err != nil {
		return err
	}
	data, err := rootAsset(root, "assets/a")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "asset: %s\n", data)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
