package main

import (
	"fmt"
	"io"
	"os"
	"unicode"
)

// tag::grammar[]
func asciiDigit(r rune) bool {
	return '0' <= r && r <= '9'
}

func patternSpace(r rune) bool {
	return unicode.Is(unicode.Pattern_White_Space, r)
}

// end::grammar[]

func run(w io.Writer) error {
	// tag::predicates[]
	checks := []struct {
		name string
		is   func(rune) bool
	}{
		{"letter", unicode.IsLetter}, {"mark", unicode.IsMark},
		{"number", unicode.IsNumber}, {"digit", unicode.IsDigit},
		{"ascii", asciiDigit}, {"punct", unicode.IsPunct},
		{"symbol", unicode.IsSymbol}, {"control", unicode.IsControl},
		{"space", unicode.IsSpace}, {"pattern", patternSpace},
		{"graphic", unicode.IsGraphic}, {"print", unicode.IsPrint},
	}
	for _, r := range "7\u0663\u00b2$\u0301\t\u00a0\u200b" {
		fmt.Fprintf(w, "%U:", r)
		for _, c := range checks {
			if c.is(r) {
				fmt.Fprint(w, " ", c.name)
			}
		}
		fmt.Fprintln(w)
	}
	// end::predicates[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
