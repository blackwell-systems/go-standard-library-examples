package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/scanner"
	"unicode"
)

// tag::policy[]
func configure(s *scanner.Scanner, input io.Reader) {
	s.Init(input)
	s.Mode = scanner.ScanIdents | scanner.ScanInts |
		scanner.ScanComments
	s.Whitespace &^= 1 << '\n'
	s.IsIdentRune = func(ch rune, i int) bool {
		return ch == '_' || unicode.IsLetter(ch) ||
			i > 0 && (unicode.IsDigit(ch) || ch == '-')
	}
}

// end::policy[]

func run(w io.Writer) error {
	var s scanner.Scanner
	configure(&s, strings.NewReader("user-name = 12\n// note\nnext"))
	for tok := s.Scan(); tok != scanner.EOF; tok = s.Scan() {
		if _, err := fmt.Fprintf(w, "%s %q\n",
			scanner.TokenString(tok), s.TokenText()); err != nil {
			return err
		}
	}
	if s.ErrorCount != 0 {
		return fmt.Errorf("scanner diagnostics: %d", s.ErrorCount)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
