package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"testing/iotest"
)

// tag::report[]
func report(dst io.Writer, src io.Reader) error {
	n, err := io.Copy(io.Discard, src)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(dst, "bytes: %d\n", n)
	return err
}

// end::report[]

// tag::example[]
func run() (err error) {
	const input = "Go library"
	f, err := os.CreateTemp("", "io-contracts-*")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close(), os.Remove(f.Name()))
	}()
	if _, err := f.WriteString(input); err != nil {
		return err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err := report(os.Stdout, f); err != nil {
		return err
	}
	src := iotest.OneByteReader(strings.NewReader(input))
	var out bytes.Buffer
	if err := report(&out, src); err != nil {
		return err
	}
	_, err = io.Copy(os.Stdout, &out)
	return err
}

// end::example[]

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
