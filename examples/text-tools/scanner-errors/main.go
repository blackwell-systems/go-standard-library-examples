package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/scanner"
)

// tag::validate[]
func validateLiteral(input string) (int, bool) {
	var s scanner.Scanner
	s.Init(strings.NewReader(input))
	s.Error = func(*scanner.Scanner, string) {}
	tok := s.Scan()
	lexeme := s.TokenText()
	end := s.Scan()
	if s.ErrorCount != 0 || end != scanner.EOF ||
		(tok != scanner.String && tok != scanner.Char) {
		return s.ErrorCount, false
	}
	_, err := strconv.Unquote(lexeme)
	return s.ErrorCount, err == nil
}

// end::validate[]

func run(w io.Writer) error {
	for _, input := range []string{
		`"\x41"`, `"\q"`, `"\uD800"`, `"\400"`,
	} {
		count, valid := validateLiteral(input)
		fmt.Fprintf(w, "%-8s diagnostics=%d valid=%t\n",
			input, count, valid)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
