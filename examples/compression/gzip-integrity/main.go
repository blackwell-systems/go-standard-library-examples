package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

const payload = `{"count":7}`

type record struct {
	Count int `json:"count"`
}

func member() ([]byte, error) {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.Name = "cedar"
	if _, err := io.WriteString(w, payload); err != nil {
		return nil, errors.Join(err, w.Close())
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// tag::tentative-json[]
func inspect(w io.Writer, compressed []byte) error {
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return err
	}
	var value record
	decodeErr := json.NewDecoder(r).Decode(&value)
	_, readErr := io.Copy(io.Discard, r)
	closeErr := r.Close()
	if _, err := fmt.Fprintf(w, "decoded=%d ok=%t\n",
		value.Count, decodeErr == nil); err != nil {
		return errors.Join(err, decodeErr, readErr, closeErr)
	}
	if decodeErr != nil || closeErr != nil {
		return errors.Join(decodeErr, readErr, closeErr)
	}
	if !errors.Is(readErr, gzip.ErrChecksum) {
		return fmt.Errorf("expected checksum failure: %v", readErr)
	}
	_, err = fmt.Fprintln(w, "checksum failure=true")
	return err
}

// end::tentative-json[]

func run(w io.Writer) error {
	b, err := member()
	if err != nil {
		return err
	}
	b[len(b)-8] ^= 1
	return inspect(w, b)
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
