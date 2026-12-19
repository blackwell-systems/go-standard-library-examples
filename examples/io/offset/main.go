package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

// tag::example[]
func update(f *os.File) error {
	if _, err := f.Write([]byte("ABCDEFGH")); err != nil {
		return err
	}
	w := io.NewOffsetWriter(f, 2)
	if _, err := w.Write([]byte("XY")); err != nil {
		return err
	}
	if _, err := w.WriteAt([]byte("Z"), 3); err != nil {
		return err
	}
	pos, err := w.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	fmt.Printf("relative position=%d\n", pos)
	if _, err := w.Write([]byte("!")); err != nil {
		return err
	}
	p := make([]byte, 8)
	_, err = f.ReadAt(p, 0)
	fmt.Printf("file: %q %v\n", p, err)
	return err
}

// end::example[]

func run() (err error) {
	f, err := os.CreateTemp("", "io-offset-*")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close(), os.Remove(f.Name()))
	}()
	return update(f)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
