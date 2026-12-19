package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

// tag::fold-cycle[]
func foldCycle(start rune) []rune {
	result := []rune{start}
	r := unicode.SimpleFold(start)
	for r != start {
		result = append(result, r)
		r = unicode.SimpleFold(r)
	}
	return result
}

// end::fold-cycle[]

// tag::case-choice[]
func lowerI() (rune, rune) {
	return unicode.ToLower('I'), unicode.TurkishCase.ToLower('I')
}

// end::case-choice[]

func run(w io.Writer) error {
	if _, err := fmt.Fprintf(w, "K orbit: %U\n", foldCycle('K')); err != nil {
		return err
	}
	a, b := lowerI()
	if _, err := fmt.Fprintf(w, "I lower: %U %U\n", a, b); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "K equals Kelvin: %t; sharp s equals ss: %t\n",
		strings.EqualFold("K", "\u212a"), strings.EqualFold("\u00df", "ss"))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
