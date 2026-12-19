package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::policies[]
func policies(text string) [3]string {
	return [3]string{
		strconv.Quote(text),
		strconv.QuoteToASCII(text),
		strconv.QuoteToGraphic(text),
	}
}

// end::policies[]

// tag::restore[]
func restore(text string) (string, error) {
	return strconv.Unquote(strconv.Quote(text))
}

// end::restore[]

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
	text := "é\u00a0\n\xff"
	for _, q := range policies(text) {
		if _, err := fmt.Fprintln(w, q); err != nil {
			return err
		}
	}
	restored, err := restore(text)
	if err != nil {
		return err
	}
	q, tail, err := prefix(`"go\n" tail`)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "same bytes: %t\nprefix: %s tail=%q\n", restored == text, q, tail)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
