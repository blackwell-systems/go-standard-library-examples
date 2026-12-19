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

// tag::level-roundtrip[]
func roundTrip(input []byte, level int) ([]byte, error) {
	var encoded bytes.Buffer
	w, err := gzip.NewWriterLevel(&encoded, level)
	if err != nil {
		return nil, err
	}
	_, err = w.Write(input)
	if err := errors.Join(err, w.Close()); err != nil {
		return nil, err
	}
	r, err := gzip.NewReader(&encoded)
	if err != nil {
		return nil, err
	}
	out, err := io.ReadAll(r)
	return out, errors.Join(err, r.Close())
}

// end::level-roundtrip[]

func run(w io.Writer) error {
	input := []byte(strings.Repeat("cedar,7\n", 8))
	for _, level := range []int{
		gzip.NoCompression, gzip.BestSpeed, gzip.DefaultCompression,
		gzip.BestCompression, gzip.HuffmanOnly,
	} {
		out, err := roundTrip(input, level)
		if err != nil {
			return err
		}
		if !bytes.Equal(out, input) {
			return fmt.Errorf("level %d: reconstruction mismatch", level)
		}
		if _, err := fmt.Fprintf(w, "level=%2d restored=%d bytes\n", level, len(out)); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
