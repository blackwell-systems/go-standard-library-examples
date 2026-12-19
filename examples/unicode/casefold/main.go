package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

func run(w io.Writer) error {
	// tag::fold-cycle[]
	for _, start := range []rune{'K', '\u03c3', '1'} {
		class := []rune{start}
		r := unicode.SimpleFold(start)
		for r != start {
			class = append(class, r)
			r = unicode.SimpleFold(r)
		}
		fmt.Fprintf(w, "%U\n", class)
	}
	fmt.Fprintln(w, "K and Kelvin:", strings.EqualFold("K", "\u212a"))
	fmt.Fprintln(w, "sharp s and ss:", strings.EqualFold("\u00df", "ss"))
	// end::fold-cycle[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
