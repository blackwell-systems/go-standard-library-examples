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

// tag::source[]
const src = `package p

var x = 1

func f() int {
	x := x + 1
	return x
}
`

// end::source[]

// tag::bindings[]
func bindings(w io.Writer, src, name string) error {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "p.go", src,
		parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	info := &types.Info{
		Defs: make(map[*ast.Ident]types.Object),
		Uses: make(map[*ast.Ident]types.Object),
	}
	var cfg types.Config
	_, err = cfg.Check("example.test/p", set,
		[]*ast.File{file}, info)
	if err != nil {
		return err
	}
	for n := range ast.Preorder(file) {
		id, ok := n.(*ast.Ident)
		if !ok || id.Name != name {
			continue
		}
		if v, ok := info.ObjectOf(id).(*types.Var); ok {
			fmt.Fprintf(w, "%v: %v declared at %v\n",
				set.Position(id.Pos()), v.Kind(), set.Position(v.Pos()))
		}
	}
	return nil
}

// end::bindings[]

func run(w io.Writer) error {
	return bindings(w, src, "x")
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
