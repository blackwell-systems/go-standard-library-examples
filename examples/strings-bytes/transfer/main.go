package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing/iotest"
)

var errFull = errors.New("destination full")

type limited struct {
	left int
	got  []byte
}

func (l *limited) Write(p []byte) (int, error) {
	n := min(len(p), l.left)
	l.got = append(l.got, p[:n]...)
	l.left -= n
	if n < len(p) {
		return n, errFull
	}
	return n, nil
}

func run(w io.Writer) error {
	// tag::input[]
	source := io.MultiReader(strings.NewReader("abc"),
		iotest.ErrReader(errors.New("source failed")))
	var b bytes.Buffer
	n, err := b.ReadFrom(source)
	fmt.Fprintf(w, "read: %d buffer=%q error: %v\n", n, b.String(), err)
	// end::input[]

	// tag::output[]
	dst := &limited{left: 2}
	n, err = b.WriteTo(dst)
	fmt.Fprintf(w, "written: %d %q buffer=%q error: %v\n",
		n, dst.got, b.String(), err)
	// end::output[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
