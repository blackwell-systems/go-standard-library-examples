package main

import (
	"fmt"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"os"
)

const src = `package p

func greet() {
	// Say it once.
	println("hi") // in English
}
`

func run(w io.Writer) error {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "original.go", src,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	show := func(label string, cfg *printer.Config, node any) {
		if err != nil {
			return
		}
		fmt.Fprintf(w, "== %s\n", label)
		err = cfg.Fprint(w, set, node)
		fmt.Fprintln(w)
	}
	// tag::printing[]
	greet := file.Decls[0]
	commented := &printer.CommentedNode{
		Node:     greet,
		Comments: file.Comments,
	}
	gofmt := &printer.Config{
		Mode:     printer.UseSpaces | printer.TabIndent,
		Tabwidth: 8,
	}
	marked := &printer.Config{
		Mode:     gofmt.Mode | printer.SourcePos,
		Tabwidth: 8,
	}
	show("declaration alone", gofmt, greet)
	show("with its comments", gofmt, commented)
	show("with SourcePos", marked, commented)
	// end::printing[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
