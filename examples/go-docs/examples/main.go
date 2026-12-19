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
	source, err := parser.ParseFile(set, "counter.go",
		input.Counter, parser.ParseComments)
	if err != nil {
		return err
	}
	test, err := parser.ParseFile(set, "counter_test.go",
		input.CounterTest, parser.ParseComments)
	if err != nil {
		return err
	}
	// tag::extract-examples[]
	for _, e := range doc.Examples(test) {
		fmt.Fprintf(w, "%q order=%d output=%q empty=%t unordered=%t\n",
			e.Name, e.Order, e.Output, e.EmptyOutput, e.Unordered)
	}
	// end::extract-examples[]
	fmt.Fprintln(w)
	// tag::associate-examples[]
	p, err := doc.NewFromFiles(set, []*ast.File{source, test},
		"example.test/counter")
	if err != nil {
		return err
	}
	list := func(item string, examples []*doc.Example) {
		for _, e := range examples {
			fmt.Fprintf(w, "%s: %q suffix=%q\n",
				item, e.Name, e.Suffix)
		}
	}
	list("package", p.Examples)
	for _, t := range p.Types {
		list(t.Name, t.Examples)
		for _, f := range t.Funcs {
			list(f.Name, f.Examples)
		}
		for _, m := range t.Methods {
			list(t.Name+"."+m.Name, m.Examples)
		}
	}
	for _, f := range p.Funcs {
		list(f.Name, f.Examples)
	}
	// end::associate-examples[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
