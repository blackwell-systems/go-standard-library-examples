package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// tag::exclusive-create[]
func createNew(name string, data []byte) (err error) {
	f, err := os.OpenFile(name,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()
	_, err = f.Write(data)
	return err
}

// end::exclusive-create[]

// tag::append-file[]
func appendData(name string, data []byte) (err error) {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()
	_, err = f.Write(data)
	return err
}

// end::append-file[]

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-open-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	name := filepath.Join(dir, "data")
	if err := createNew(name, []byte("A")); err != nil {
		return err
	}
	exists := errors.Is(createNew(name, []byte("B")), fs.ErrExist)
	if err := appendData(name, []byte("C")); err != nil {
		return err
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "exclusive collision=%t data=%s\n", exists, data)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
