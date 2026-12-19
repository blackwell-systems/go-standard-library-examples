package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::roundtrip[]
func compress(dst io.Writer, src io.Reader) error {
	w := gzip.NewWriter(dst)
	_, err := io.Copy(w, src)
	return errors.Join(err, w.Close())
}

func decompress(dst io.Writer, src io.Reader) error {
	r, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, r)
	return errors.Join(err, r.Close())
}

// end::roundtrip[]

func run(w io.Writer) error {
	var encoded, decoded bytes.Buffer
	if err := compress(&encoded, strings.NewReader("station=cedar\n")); err != nil {
		return err
	}
	if err := decompress(&decoded, &encoded); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "restored=%q\n", decoded.String())
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
