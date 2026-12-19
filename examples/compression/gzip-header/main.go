package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

// tag::header[]
func encode(dst io.Writer) error {
	w := gzip.NewWriter(dst)
	w.Header.Name = "caf\u00e9.txt"
	w.Comment = "station"
	w.Extra = []byte{1, 2}
	w.ModTime = time.Unix(1700000000, 0)
	w.OS = 3
	_, err := io.WriteString(w, "cedar")
	return errors.Join(err, w.Close())
}

func readHeader(src io.Reader) (gzip.Header, error) {
	r, err := gzip.NewReader(src)
	if err != nil {
		return gzip.Header{}, err
	}
	h := r.Header
	_, err = io.Copy(io.Discard, r)
	return h, errors.Join(err, r.Close())
}

// end::header[]

func run(w io.Writer) error {
	var b bytes.Buffer
	if err := encode(&b); err != nil {
		return err
	}
	h, err := readHeader(&b)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "name=%s comment=%s extra=%x\nmtime=%d os=%d\n",
		h.Name, h.Comment, h.Extra, h.ModTime.Unix(), h.OS)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
