package main

import (
	"bytes"
	"compress/lzw"
	"fmt"
	"io"
	"os"
)

// tag::lzw-reuse[]
func transfer(w *lzw.Writer, r *lzw.Reader,
	input []byte, order lzw.Order, width int) ([]byte, error) {
	var encoded bytes.Buffer
	w.Reset(&encoded, order, width)
	if _, err := w.Write(input); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	r.Reset(&encoded, order, width)
	return io.ReadAll(r)
}

// end::lzw-reuse[]

// tag::lzw-reuse-use[]
func run(out io.Writer) error {
	w := lzw.NewWriter(io.Discard, lzw.LSB, 8).(*lzw.Writer)
	r := lzw.NewReader(nil, lzw.LSB, 8).(*lzw.Reader)

	data, err := transfer(w, r, []byte("cedar"), lzw.LSB, 8)
	fmt.Fprintf(out, "LSB 8: %q, %v\n", data, err)
	data, err = transfer(w, r, []byte{0, 1, 4}, lzw.MSB, 2)
	fmt.Fprintf(out, "MSB 2: %v, %v\n", data, err)
	data, err = transfer(w, r, []byte{0, 1, 3}, lzw.MSB, 2)
	fmt.Fprintf(out, "MSB 2: %v, %v\n", data, err)
	return nil
}

// end::lzw-reuse-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
