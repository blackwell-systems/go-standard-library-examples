package main

import (
	"compress/flate"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::suffix[]
func run(out io.Writer) error {
	const input = "\x01\x05\x00\xfa\xffcedarTAIL"

	direct := strings.NewReader(input)
	data, err := io.ReadAll(flate.NewReader(direct))
	fmt.Fprintf(out, "%q, %v, %d bytes left\n", data, err, direct.Len())

	// The struct has a Read method but no ReadByte method.
	source := strings.NewReader(input)
	wrapped := struct{ io.Reader }{source}
	data, err = io.ReadAll(flate.NewReader(wrapped))
	fmt.Fprintf(out, "%q, %v, %d bytes left\n", data, err, source.Len())
	return nil
}

// end::suffix[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
