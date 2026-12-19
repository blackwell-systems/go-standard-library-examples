package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

func run(w io.Writer) error {
	// tag::forward[]
	const s = "A\uFFFD\xff\u20ac"
	for offset := 0; offset < len(s); {
		r, n := utf8.DecodeRuneInString(s[offset:])
		fmt.Fprintf(w, "%d: %U width=%d bytes=% x\n",
			offset, r, n, s[offset:offset+n])
		offset += n
	}
	// end::forward[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
