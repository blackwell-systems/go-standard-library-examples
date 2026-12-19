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
	// tag::temporary-use[]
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
	saved := filepath.Join(dir, "saved")
	if err := os.Rename(name, saved); err != nil {
		return err
	}
	info, err := os.Stat(saved)
	if err != nil {
		return err
	}
	_, err = os.Stat(name)
	fmt.Fprintf(w, "saved size=%d old name missing=%t\n",
		info.Size(), errors.Is(err, fs.ErrNotExist))
	// end::temporary-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
