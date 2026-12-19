package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"os"
)

//go:embed testdata/sample.go
var input string

// tag::remove[]
func remove(src, name string) ([]byte, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "sample.go", src,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	comments := ast.NewCommentMap(set, file, file.Comments)
	kept := file.Decls[:0]
	for _, decl := range file.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if ok && f.Recv == nil && f.Name.Name == name {
			continue
		}
		kept = append(kept, decl)
	}
	file.Decls = kept
	file.Comments = comments.Filter(file).Comments()
	var staged bytes.Buffer
	if err := format.Node(&staged, set, file); err != nil {
		return nil, err
	}
	return staged.Bytes(), nil
}

// end::remove[]

func run(w io.Writer) error {
	out, err := remove(input, "Drop")
	if err != nil {
		return err
	}
	_, err = w.Write(out)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
