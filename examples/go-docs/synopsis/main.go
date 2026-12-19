package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/go-docs/input"
)

func run(w io.Writer) error {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "counter.go",
		input.Counter, parser.ParseComments)
	if err != nil {
		return err
	}
	p, err := doc.NewFromFiles(set, []*ast.File{file},
		"example.test/counter")
	if err != nil {
		return err
	}
	// tag::synopsis[]
	for _, text := range []string{
		"Open reads\na file. The caller must close it.",
		"Add takes a unit, e.g. kilograms. It may round.",
		"Join returns a [Counter]. Both counts are kept.",
		"Copyright 2026 A. Author. All rights reserved.",
		"Authorize checks a token. It may block.",
	} {
		fmt.Fprintf(w, "%q\n", p.Synopsis(text))
	}
	fmt.Fprintf(w, "%q\n",
		doc.Synopsis("Join returns a [Counter]. Both counts are kept."))
	// end::synopsis[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
