package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
)

// tag::span[]
func span(set *token.FileSet, file *token.File, src []byte,
	start, end token.Pos) (string, bool) {
	if set.File(start) != file || set.File(end) != file ||
		end < start || file.Size() != len(src) {
		return "", false
	}
	return string(src[file.Offset(start):file.Offset(end)]), true
}

// end::span[]

func run(w io.Writer) error {
	// tag::positions[]
	src := []byte("package p\n" +
		"//line virtual.go:20:5\n" +
		"var café = 1\n")
	set := token.NewFileSet()
	tree, err := parser.ParseFile(set, "physical.go", src,
		parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	file := set.File(tree.FileStart)
	decl := tree.Decls[0].(*ast.GenDecl)
	id := decl.Specs[0].(*ast.ValueSpec).Names[0]
	fmt.Fprintln(w, "physical:", set.PositionFor(id.Pos(), false))
	fmt.Fprintln(w, "adjusted:", set.Position(id.Pos()))
	text, ok := span(set, file, src, id.Pos(), id.End())
	fmt.Fprintf(w, "source: %q %t\n", text, ok)

	other := set.AddFile("other.go", -1, 4)
	text, ok = span(set, file, src, other.Pos(0), other.Pos(4))
	fmt.Fprintf(w, "other file: %q %t\n", text, ok)
	fmt.Fprintln(w, "clamped offset:", file.Offset(other.Pos(4)),
		"of", file.Size())
	// end::positions[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
