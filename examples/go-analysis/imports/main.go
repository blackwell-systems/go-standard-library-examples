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

// tag::importer[]
type packages map[string]*types.Package

func (p packages) Import(path string) (*types.Package, error) {
	if pkg, ok := p[path]; ok {
		return pkg, nil
	}
	return nil, errors.New("not loaded")
}

func check(path, src string, deps packages) (*types.Package, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "x.go", src,
		parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	cfg := types.Config{Importer: deps}
	return cfg.Check(path, set, []*ast.File{file}, nil)
}

// end::importer[]

func run(w io.Writer) error {
	// tag::consistency[]
	const unit = "package unit\ntype Meter int\n"
	const app = "package app\n" +
		"import \"example.test/unit\"\nvar Height unit.Meter\n"
	deps := packages{}
	_, err := check("example.test/app", app, deps)
	fmt.Fprintln(w, err)

	first, err := check("example.test/unit", unit, nil)
	if err != nil {
		return err
	}
	second, err := check("example.test/unit", unit, nil)
	if err != nil {
		return err
	}
	deps[first.Path()] = first
	user, err := check("example.test/app", app, deps)
	if err != nil {
		return err
	}
	height := user.Scope().Lookup("Height").Type()
	for _, pkg := range []*types.Package{first, second} {
		meter := pkg.Scope().Lookup("Meter").Type()
		fmt.Fprintln(w, height, meter, types.Identical(height, meter))
	}
	// end::consistency[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
