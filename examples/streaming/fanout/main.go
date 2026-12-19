package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::two-byte-writer[]
type twoByteWriter struct{ bytes.Buffer }

func (t *twoByteWriter) Write(p []byte) (int, error) {
	if len(p) <= 2 {
		return t.Buffer.Write(p)
	}
	n, _ := t.Buffer.Write(p[:2])
	return n, errors.New("destination refused")
}

// end::two-byte-writer[]

func run(w io.Writer) error {
	// tag::fanout-prefix[]
	var first, last bytes.Buffer
	var middle twoByteWriter
	all := io.MultiWriter(&first, &middle, &last)
	n, err := all.Write([]byte("oak"))
	fmt.Fprintln(w, n, err)
	fmt.Fprintf(w, "first=%q middle=%q last=%q\n",
		first.String(), middle.String(), last.String())
	// end::fanout-prefix[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
