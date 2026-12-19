package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// tag::temporary-resource[]
func temporary(dir string, data []byte) (name string, err error) {
	f, err := os.CreateTemp(dir, "data-*.tmp")
	if err != nil {
		return "", err
	}
	name = f.Name()
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return "", errors.Join(err, os.Remove(name))
	}
	return name, nil
}

// end::temporary-resource[]

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-links-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	name, err := temporary(dir, []byte("content"))
	if err != nil {
		return err
	}
	renamed := filepath.Join(dir, "saved")
	if err := os.Rename(name, renamed); err != nil {
		return err
	}
	info, err := os.Stat(renamed)
	if err != nil {
		return err
	}
	_, oldErr := os.Stat(name)
	_, err = fmt.Fprintf(w, "regular=%t size=%d old missing=%t\n",
		info.Mode().IsRegular(), info.Size(), errors.Is(oldErr, fs.ErrNotExist))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
