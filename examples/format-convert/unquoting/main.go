package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

func run(w io.Writer) error {
	// tag::restore[]
	text := "é\u00a0\n\xff"
	restored, err := strconv.Unquote(strconv.Quote(text))
	fmt.Fprintf(w, "same bytes: %t %v\n", restored == text, err)

	for _, literal := range []string{
		`"a\tb"`,
		"`a\\tb`",
		"`a\r\nb`",
		`'x'`,
		`'xy'`,
		`"a" tail`,
	} {
		value, err := strconv.Unquote(literal)
		fmt.Fprintf(w, "%q %v\n", value, err)
	}
	// end::restore[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
