package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/scanner"
)

func run(w io.Writer) error {
	// tag::lookahead[]
	var s scanner.Scanner
	s.Init(strings.NewReader("α+\nβ"))
	s.Filename = "sum.txt"
	show := func(call string, ch rune) {
		fmt.Fprintf(w, "%s %-5s text=%-4q start=%v next=%v\n",
			call, scanner.TokenString(ch), s.TokenText(),
			s.Position, s.Pos())
	}
	show("Scan", s.Scan())
	show("Peek", s.Peek())
	show("Next", s.Next())
	show("Scan", s.Scan())
	// end::lookahead[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
