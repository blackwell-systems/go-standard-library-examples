package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

func run(w io.Writer) error {
	// tag::special[]
	const s = "i stra\u00dfe"
	fmt.Fprintf(w, "ordinary: %+q\n", strings.ToUpper(s))
	fmt.Fprintf(w, "Turkish:  %+q\n",
		strings.ToUpperSpecial(unicode.TurkishCase, s))
	// end::special[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
