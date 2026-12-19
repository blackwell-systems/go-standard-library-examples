package main

import (
	"bytes"
	"compress/lzw"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::lzw-reuse[]
func transfer(w *lzw.Writer, r *lzw.Reader,
	input []byte, order lzw.Order, width int) ([]byte, error) {
	var encoded bytes.Buffer
	w.Reset(&encoded, order, width)
	_, err := w.Write(input)
	if err := errors.Join(err, w.Close()); err != nil {
		return nil, err
	}
	r.Reset(&encoded, order, width)
	out, err := io.ReadAll(r)
	return out, errors.Join(err, r.Close())
}

// end::lzw-reuse[]

func run(out io.Writer) error {
	var w lzw.Writer
	var r lzw.Reader
	for _, input := range []string{"cedar", "maple"} {
		got, err := transfer(&w, &r, []byte(input), lzw.LSB, 8)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "restored=%q\n", got); err != nil {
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
