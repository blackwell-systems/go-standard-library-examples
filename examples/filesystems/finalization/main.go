package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type durableFile interface {
	Sync() error
	Close() error
}

// tag::finish-file[]
func finish(buffer *bufio.Writer, file durableFile) error {
	if err := buffer.Flush(); err != nil {
		return errors.Join(err, file.Close())
	}
	syncErr := file.Sync()
	return errors.Join(syncErr, file.Close())
}

// end::finish-file[]

// tag::publish-sibling[]
func publishSibling(name string, data []byte) (err error) {
	f, err := os.CreateTemp(filepath.Dir(name), ".book-stage-")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(f.Name()))
		}
	}()
	buffer := bufio.NewWriter(f)
	if _, err := buffer.Write(data); err != nil {
		return errors.Join(err, f.Close())
	}
	if err := finish(buffer, f); err != nil {
		return err
	}
	return os.Rename(f.Name(), name)
}

// end::publish-sibling[]

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-finish-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	name := filepath.Join(dir, "published")
	if err := publishSibling(name, []byte("ready")); err != nil {
		return err
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "published=%s\n", data)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
