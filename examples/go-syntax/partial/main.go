package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"os"
)

// tag::partial[]
func report(w io.Writer, src string) {
	set := token.NewFileSet()
	tree, err := parser.ParseFile(set, "p.go", src,
		parser.SkipObjectResolution)
	fmt.Fprintf(w, "%q\n", src)
	scanner.PrintError(w, err)
	for _, decl := range tree.Decls {
		ast.Inspect(decl, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.BadDecl, *ast.BadExpr, *ast.BadStmt:
				fmt.Fprintf(w, "%T at %v\n", n, set.Position(n.Pos()))
			}
			return true
		})
	}
	fmt.Fprintln(w, "declarations:", len(tree.Decls), "ok:", err == nil)
}

// end::partial[]

func run(w io.Writer) error {
	report(w, "package p\nvar y = 1\nvar x =\n")
	report(w, "package p\nx := 1\nvar y = 1\n")
	report(w, "package p\nvar x int = \"text\"\n")
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
