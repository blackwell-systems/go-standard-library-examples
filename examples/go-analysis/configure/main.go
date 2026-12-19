package main

import (
	"errors"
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

var limit int = 1 << 40

func wait() {
	var total int
	for range 3 {
	}
}
`

// end::source[]

// tag::check-package[]
func check(src string, cfg types.Config) (*types.Package, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "p.go", src,
		parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	return cfg.Check("example.test/p", set, []*ast.File{file}, nil)
}

// end::check-package[]

// tag::configure[]
func report(w io.Writer, arch, version string, all bool) error {
	sizes := types.SizesFor("gc", arch)
	if sizes == nil {
		return fmt.Errorf("unknown architecture %s", arch)
	}
	cfg := types.Config{GoVersion: version, Sizes: sizes}
	if all {
		cfg.Error = func(err error) {
			if e, ok := errors.AsType[types.Error](err); ok {
				fmt.Fprintf(w, "  soft=%t %v\n", e.Soft, e)
			}
		}
	}
	fmt.Fprintln(w, arch, version)
	pkg, err := check(src, cfg)
	if e, ok := errors.AsType[types.Error](err); ok {
		fmt.Fprintf(w, "  returned %v, complete=%t\n",
			e.Fset.Position(e.Pos), pkg.Complete())
		return nil
	}
	return err
}

// end::configure[]

func run(w io.Writer) error {
	err := errors.Join(
		report(w, "amd64", "go1.27", true),
		report(w, "386", "go1.21", true),
		report(w, "386", "go1.21", false),
	)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
