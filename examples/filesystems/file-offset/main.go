package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// tag::positional[]
func sample(f *os.File) (at, next string, err error) {
	if _, err := f.Seek(1, io.SeekStart); err != nil {
		return "", "", err
	}
	var b [2]byte
	if _, err := f.ReadAt(b[:], 3); err != nil {
		return "", "", err
	}
	at = string(b[:])
	if _, err := io.ReadFull(f, b[:]); err != nil {
		return "", "", err
	}
	return at, string(b[:]), nil
}

// end::positional[]

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-offset-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	f, err := os.Create(filepath.Join(dir, "data"))
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()
	if _, err := f.WriteString("abcdef"); err != nil {
		return err
	}
	at, next, err := sample(f)
	if err != nil {
		return err
	}
	if _, err := f.WriteAt([]byte("XY"), 4); err != nil {
		return err
	}
	pos, err := f.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "ReadAt=%s next=%s cursor=%d\n",
		at, next, pos); err != nil {
		return err
	}
	if _, err := fmt.Fprint(w, "after WriteAt: "); err != nil {
		return err
	}
	if _, err := io.Copy(w, f); err != nil {
		return err
	}
	_, err = fmt.Fprintln(w)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
