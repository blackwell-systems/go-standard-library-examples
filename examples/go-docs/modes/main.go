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

const (
	path = "example.test/counter"
	row  = "%-20s %6v %7v %6v %7v %9v\n"
)

// tag::declaration-policy[]
func show(w io.Writer, name string, mode doc.Mode) error {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "counter.go",
		input.Counter, parser.ParseComments)
	if err != nil {
		return err
	}
	p, err := doc.NewFromFiles(set, []*ast.File{file}, path, mode)
	if err != nil {
		return err
	}
	var fields, funcs, bodies, docs int
	for n := range ast.Preorder(file) {
		switch n := n.(type) {
		case *ast.StructType:
			fields += n.Fields.NumFields()
		case *ast.FuncDecl:
			funcs++
			if n.Body != nil {
				bodies++
			}
			if n.Doc != nil {
				docs++
			}
		}
	}
	fmt.Fprintf(w, row, name, len(p.Funcs), fields, funcs, bodies, docs)
	return nil
}

// end::declaration-policy[]

func run(w io.Writer) error {
	fmt.Fprintf(w, row, "mode", "listed", "fields", "funcs",
		"bodies", "comments")
	for _, m := range []struct {
		label string
		mode  doc.Mode
	}{
		{"default", 0},
		{"PreserveAST", doc.PreserveAST},
		{"AllDecls", doc.AllDecls},
		{"PreserveAST|AllDecls", doc.PreserveAST | doc.AllDecls},
	} {
		if err := show(w, m.label, m.mode); err != nil {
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
