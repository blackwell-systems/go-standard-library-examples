package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::prefix[]
func prefix(input string) (string, string, error) {
	quoted, err := strconv.QuotedPrefix(input)
	if err != nil {
		return "", "", err
	}
	return quoted, input[len(quoted):], nil
}

// end::prefix[]

func run(w io.Writer) error {
	q, tail, err := prefix(`"go\n" tail`)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s %q\n", q, tail)

	// tag::unquote-char[]
	for _, s := range []string{`\xffz`, `\u00ffz`} {
		r, multibyte, tail, err := strconv.UnquoteChar(s, '"')
		fmt.Fprintf(w, "%-7s %#x %t %q %v\n", s, r, multibyte, tail, err)
	}
	// end::unquote-char[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
