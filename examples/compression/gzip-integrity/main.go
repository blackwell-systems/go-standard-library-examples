package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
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
	if _, err := io.WriteString(w, payload); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// tag::tentative-json[]
func inspect(out io.Writer, name string, compressed []byte) error {
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return err
	}
	var value record
	decode := json.NewDecoder(r).Decode(&value)
	_, rest := io.Copy(io.Discard, r)
	fmt.Fprintf(out, "%s: count=%d, %v\n", name, value.Count, decode)
	fmt.Fprintf(out, "  rest: %v; close: %v\n", rest, r.Close())
	return nil
}

// end::tentative-json[]

// tag::tentative-use[]
func run(out io.Writer) error {
	b, err := member()
	if err != nil {
		return err
	}
	if err := inspect(out, "intact", b); err != nil {
		return err
	}
	if err := inspect(out, "cut short", b[:len(b)-4]); err != nil {
		return err
	}
	b[len(b)-8] ^= 1 // the first byte of the CRC32
	return inspect(out, "changed CRC32", b)
}

// end::tentative-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
