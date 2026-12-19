package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
)

const src = `package p

type A int
type B int
type Alias = A
`

func load() (*types.Package, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "p.go", src,
		parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var cfg types.Config
	return cfg.Check("example.test/p", set, []*ast.File{file}, nil)
}

func run(w io.Writer) error {
	pkg, err := load()
	if err != nil {
		return err
	}
	// tag::type-relationships[]
	a := pkg.Scope().Lookup("A").Type()
	for _, name := range []string{"Alias", "B"} {
		t := pkg.Scope().Lookup(name).Type()
		fmt.Fprintf(w, "%s: identical=%t underlying=%t "+
			"assignable=%t convertible=%t\n", name,
			types.Identical(a, t),
			types.Identical(a.Underlying(), t.Underlying()),
			types.AssignableTo(a, t), types.ConvertibleTo(a, t))
	}
	// end::type-relationships[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
