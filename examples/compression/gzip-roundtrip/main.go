package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing/iotest"
)

// tag::roundtrip[]
func compress(dst io.Writer, src io.Reader) error {
	w := gzip.NewWriter(dst)
	if _, err := io.Copy(w, src); err != nil {
		return err // leave the member unfinished
	}
	return w.Close()
}

func decompress(dst io.Writer, src io.Reader) error {
	r, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	_, err = io.Copy(dst, r)
	return err
}

// end::roundtrip[]

// tag::roundtrip-use[]
func run(out io.Writer) error {
	broken := io.MultiReader(strings.NewReader("station=ce"),
		iotest.ErrReader(errors.New("connection lost")))
	for _, src := range []io.Reader{
		strings.NewReader("station=cedar\n"),
		strings.NewReader(""),
		broken,
	} {
		var encoded, decoded bytes.Buffer
		sent := compress(&encoded, src)
		received := decompress(&decoded, &encoded)
		_, err := fmt.Fprintf(out, "sent: %v; received: %q, %v\n",
			sent, decoded.String(), received)
		if err != nil {
			return err
		}
	}
	return nil
}

// end::roundtrip-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
