package main

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
)

//go:embed testdata/sample.go
var src string

// tag::describe[]
func describe(w io.Writer, file *ast.File) {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			fmt.Fprintln(w, "func", d.Name.Name,
				"method:", d.Recv != nil,
				"parameters:", d.Type.Params.NumFields(),
				"entries:", len(d.Type.Params.List))
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.ImportSpec:
					fmt.Fprintln(w, d.Tok, s.Name, s.Path.Value)
				case *ast.TypeSpec:
					fmt.Fprintln(w, d.Tok, s.Name,
						"alias:", s.Assign.IsValid(),
						"type parameters:", s.TypeParams.NumFields())
				}
			}
		}
	}
}

// end::describe[]

func run(w io.Writer) error {
	file, err := parser.ParseFile(token.NewFileSet(), "sample.go", src,
		parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	describe(w, file)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
