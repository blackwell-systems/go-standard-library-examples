package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// tag::finish-file[]
type durableFile interface {
	Sync() error
	Close() error
}

func finish(buffer *bufio.Writer, file durableFile) error {
	if err := buffer.Flush(); err != nil {
		return errors.Join(err, file.Close())
	}
	syncErr := file.Sync()
	return errors.Join(syncErr, file.Close())
}

// end::finish-file[]

// tag::publish-sibling[]
func publishSibling(name string, data []byte,
	perm fs.FileMode) (err error) {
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
	_, writeErr := buffer.Write(data)
	if err := errors.Join(writeErr, f.Chmod(perm)); err != nil {
		return errors.Join(err, f.Close())
	}
	if err := finish(buffer, f); err != nil {
		return err
	}
	return os.Rename(f.Name(), name)
}

// end::publish-sibling[]

// tag::sync-directory[]
func syncDirectory(name string) error {
	dir, err := os.Open(name)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

// end::sync-directory[]

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-finish-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	// tag::publish-use[]
	name := filepath.Join(dir, "published")
	if err := os.WriteFile(name, []byte("old"), 0o600); err != nil {
		return err
	}
	if err := publishSibling(name, []byte("new"), 0o640); err != nil {
		return err
	}
	if err := syncDirectory(dir); err != nil {
		return err
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	info, err := os.Stat(name)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s %v\n", data, info.Mode())
	// end::publish-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
