package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// tag::read-at[]
func readAt() error {
	r := strings.NewReader("ABCDEFGH")
	p := make([]byte, 3)
	for _, off := range []int64{2, 6} {
		n, err := r.ReadAt(p, off)
		fmt.Printf("at %d: %q %v\n", off, p[:n], err)
		if err != nil && err != io.EOF {
			return err
		}
	}
	n, err := r.Read(p)
	fmt.Printf("next Read: %q %v\n", p[:n], err)
	return err
}

// end::read-at[]

// tag::write-at[]
func writeAt(f *os.File) error {
	if _, err := f.Write([]byte("ABCDEFGH")); err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	n, err := f.WriteAt([]byte("XY"), 2)
	if err != nil {
		return fmt.Errorf("replace: %w", err)
	}
	pos, err := f.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	fmt.Printf("WriteAt: %d pos=%d\n", n, pos)
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	data, err := io.ReadAll(f)
	fmt.Printf("file: %q %v\n", data, err)
	return err
}

// end::write-at[]

// tag::cleanup[]
func run() (err error) {
	if err := readAt(); err != nil {
		return err
	}
	f, err := os.CreateTemp("", "io-at-*")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close(), os.Remove(f.Name()))
	}()
	return writeAt(f)
}

// end::cleanup[]

// tag::example[]
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// end::example[]
