package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/scanner"
)

// tag::tokens[]
func run(w io.Writer) error {
	var s scanner.Scanner
	s.Init(strings.NewReader("rate = 12.5 // note\nname = \"A\""))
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

// end::tokens[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
