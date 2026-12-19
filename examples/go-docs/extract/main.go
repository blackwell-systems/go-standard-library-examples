package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io"
	"os"
	"slices"

	"github.com/blackwell-systems/go-standard-library-examples/examples/go-docs/input"
)

// tag::extract-package[]
func extract(name, src, path string) (*doc.Package, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, name, src,
		parser.ParseComments)
	if err != nil {
		return nil, err
	}
	return doc.NewFromFiles(set, []*ast.File{file}, path)
}

// end::extract-package[]

func run(w io.Writer) error {
	// tag::package-fields[]
	p, err := extract("counter.go", input.Counter,
		"example.test/counter")
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "name %s, path %s, files %v\n",
		p.Name, p.ImportPath, p.Filenames)
	fmt.Fprintf(w, "doc %q\n", p.Doc)
	// end::package-fields[]
	fmt.Fprintln(w)
	index(w, p)
	return nil
}

// tag::index[]
func index(w io.Writer, p *doc.Package) {
	for _, v := range slices.Concat(p.Consts, p.Vars) {
		fmt.Fprintln(w, v.Decl.Tok, v.Names, "-", p.Synopsis(v.Doc))
	}
	for _, t := range p.Types {
		fmt.Fprintln(w, "type", t.Name, "-", p.Synopsis(t.Doc))
		for _, v := range slices.Concat(t.Consts, t.Vars) {
			fmt.Fprintln(w, " ", v.Decl.Tok, v.Names, "-",
				p.Synopsis(v.Doc))
		}
		for _, f := range t.Funcs {
			fmt.Fprintln(w, "  func", f.Name, "-", p.Synopsis(f.Doc))
		}
		for _, m := range t.Methods {
			fmt.Fprintf(w, "  method (%s) %s - %s\n",
				m.Recv, m.Name, p.Synopsis(m.Doc))
		}
	}
	for _, f := range p.Funcs {
		fmt.Fprintln(w, "func", f.Name, "-", p.Synopsis(f.Doc))
	}
	for _, n := range p.Notes["BUG"] {
		fmt.Fprintf(w, "bug, reported by %s: %q\n", n.UID, n.Body)
	}
}

// end::index[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
