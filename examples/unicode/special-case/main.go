package main

import (
	"fmt"
	"io"
	"os"
	"unicode"
)

func run(w io.Writer) error {
	// tag::case-choice[]
	turkish := unicode.TurkishCase
	for _, r := range []rune{'i', 'I', 'k'} {
		fmt.Fprintf(w, "%c upper: %U Turkish %U\n",
			r, unicode.ToUpper(r), turkish.ToUpper(r))
		fmt.Fprintf(w, "%c lower: %U Turkish %U\n",
			r, unicode.ToLower(r), turkish.ToLower(r))
	}
	// end::case-choice[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
