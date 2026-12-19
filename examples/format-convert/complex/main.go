package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

func run(w io.Writer) error {
	// tag::complex[]
	for _, text := range []string{
		"1.25-2.5i", "(1.25-2.5i)", "3i", "0.1", "1 + 2i", "1e39+1i",
	} {
		v, err := strconv.ParseComplex(text, 64)
		fmt.Fprintf(w, "%s %v\n",
			strconv.FormatComplex(v, 'g', -1, 64), err)
	}
	// end::complex[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
