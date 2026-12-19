package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"os"
)

// tag::scan[]
func scan(w io.Writer, src string) {
	set := token.NewFileSet()
	file := set.AddFile("input.go", -1, len(src))
	report := func(pos token.Position, msg string) {
		fmt.Fprintf(w, "  %v: %s\n", pos, msg)
	}
	var s scanner.Scanner
	s.Init(file, []byte(src), report, 0)
	fmt.Fprintf(w, "%q\n", src)
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		fmt.Fprintf(w, "  offset %d width %d %v %q\n",
			file.Offset(pos), s.End()-pos, tok, lit)
	}
	fmt.Fprintln(w, "  errors:", s.ErrorCount)
}

// end::scan[]

func run(w io.Writer) error {
	scan(w, "x;\ny\n")
	scan(w, "`a\r\nb`")
	scan(w, "x = \"abc\n")
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
