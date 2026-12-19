package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/scanner"
)

// tag::positions[]
func run(w io.Writer) error {
	var s scanner.Scanner
	s.Init(strings.NewReader("α\tβ\r\ncat"))
	for tok := s.Scan(); tok != scanner.EOF; tok = s.Scan() {
		p := s.Position
		if _, err := fmt.Fprintf(w, "%s: byte=%d line=%d column=%d\n",
			s.TokenText(), p.Offset, p.Line, p.Column); err != nil {
			return err
		}
	}
	if s.ErrorCount != 0 {
		return fmt.Errorf("scanner diagnostics: %d", s.ErrorCount)
	}
	return nil
}

// end::positions[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
