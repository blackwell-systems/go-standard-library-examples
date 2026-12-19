package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"io"
	"os"
	"slices"
)

func callers(stack []ast.Node) []string {
	var names []string
	for _, n := range stack {
		if call, ok := n.(*ast.CallExpr); ok {
			names = append(names, call.Fun.(*ast.Ident).Name)
		}
	}
	return names
}

func run(w io.Writer) error {
	// tag::inspect[]
	root, err := parser.ParseExpr("f(x, func() { g(y) }, h(z))")
	if err != nil {
		return err
	}
	ast.Inspect(root, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			fmt.Fprintln(w, "outside the literal:", id.Name)
		}
		_, literal := n.(*ast.FuncLit)
		return !literal
	})
	// end::inspect[]

	// tag::stack[]
	var kept, copied []ast.Node
	ast.PreorderStack(root, nil,
		func(n ast.Node, stack []ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if ok && id.Name == "y" {
				fmt.Fprintln(w, "y is inside:", callers(stack))
				kept, copied = stack, slices.Clone(stack)
			}
			return true
		})
	fmt.Fprintln(w, "copied:", callers(copied))
	fmt.Fprintln(w, "kept without a copy:", callers(kept))
	// end::stack[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
