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
	for _, input := range []string{`"\x41"`, `"\uD800"`, `"\400"`} {
		count, valid := validateLiteral(input)
		if _, err := fmt.Fprintf(w, "%q diagnostics=%d value-valid=%t\n",
			input, count, valid); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
