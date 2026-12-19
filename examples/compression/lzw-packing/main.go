package main

import (
	"compress/lzw"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::lzw-packing[]
func unpack(src io.Reader, order lzw.Order, width int) ([]byte, error) {
	r := lzw.NewReader(src, order, width)
	defer r.Close()
	return io.ReadAll(r)
}

// end::lzw-packing[]

// tag::lzw-use[]
func run(out io.Writer) error {
	for _, c := range []struct {
		data  string
		name  string
		order lzw.Order
		width int
	}{
		{"\x54\x01", "LSB", lzw.LSB, 2},
		{"\x8a\x80", "MSB", lzw.MSB, 2},
		{"\x08\xa1\x9a", "LSB", lzw.LSB, 3},
		{"\x80\x1a\xa9", "MSB", lzw.MSB, 3},
		// The other lines use wrong settings or incomplete data.
		{"\x54\x01", "MSB", lzw.MSB, 2},
		{"\x08\xa1\x9a", "MSB", lzw.MSB, 3},
		{"\x08\xa1\x9a", "LSB", lzw.LSB, 2},
		{"\x54", "LSB", lzw.LSB, 2},
	} {
		got, err := unpack(strings.NewReader(c.data), c.order, c.width)
		fmt.Fprintf(out, "% -8x %s %d: %v, %v\n",
			c.data, c.name, c.width, got, err)
	}
	return nil
}

// end::lzw-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
