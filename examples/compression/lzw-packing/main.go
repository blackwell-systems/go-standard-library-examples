package main

import (
	"bytes"
	"compress/lzw"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::lzw-packing[]
func pack(dst io.Writer, input []byte,
	order lzw.Order, width int) error {
	w := lzw.NewWriter(dst, order, width)
	_, err := w.Write(input)
	return errors.Join(err, w.Close())
}

func unpack(src io.Reader, order lzw.Order,
	width int) ([]byte, error) {
	r := lzw.NewReader(src, order, width)
	out, err := io.ReadAll(r)
	return out, errors.Join(err, r.Close())
}

// end::lzw-packing[]

func run(out io.Writer) error {
	for _, tc := range []struct {
		name  string
		order lzw.Order
	}{{"LSB", lzw.LSB}, {"MSB", lzw.MSB}} {
		var b bytes.Buffer
		if err := pack(&b, []byte{2}, tc.order, 2); err != nil {
			return err
		}
		got, err := unpack(bytes.NewReader(b.Bytes()), tc.order, 2)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "%s restored=%v\n", tc.name, got); err != nil {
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
