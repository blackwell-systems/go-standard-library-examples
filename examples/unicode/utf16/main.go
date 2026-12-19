package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf16"
)

func run(w io.Writer) error {
	// tag::pair[]
	for _, r := range []rune{0x1f600, 'A'} {
		hi, lo := utf16.EncodeRune(r)
		fmt.Fprintf(w, "%U: units=%d pair=%04X %04X decoded=%U\n",
			r, utf16.RuneLen(r), hi, lo, utf16.DecodeRune(hi, lo))
	}
	// end::pair[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
