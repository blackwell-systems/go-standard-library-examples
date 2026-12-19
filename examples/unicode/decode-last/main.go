package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

func run(w io.Writer) error {
	// tag::reverse[]
	const s = "A\uFFFD\xff\u20ac"
	for end := len(s); end > 0; {
		r, n := utf8.DecodeLastRuneInString(s[:end])
		end -= n
		fmt.Fprintf(w, "%d: %U width=%d\n", end, r, n)
	}
	// end::reverse[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
