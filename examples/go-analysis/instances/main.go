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

type Celsius int

type Box[T ~int] struct{ Value T }

func Put[T ~int](v T) Box[T] { return Box[T]{v} }

var b = Put(Celsius(3))
`

// end::source[]

func run(w io.Writer) error {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "p.go", src,
		parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	// tag::instances[]
	info := &types.Info{
		Instances: make(map[*ast.Ident]types.Instance),
	}
	var cfg types.Config
	pkg, err := cfg.Check("example.test/p", set,
		[]*ast.File{file}, info)
	if err != nil {
		return err
	}
	local := types.RelativeTo(pkg)
	for n := range ast.Preorder(file) {
		id, ok := n.(*ast.Ident)
		if !ok {
			continue
		}
		if inst, ok := info.Instances[id]; ok {
			fmt.Fprintf(w, "line %d: %s with %s is %s\n",
				set.Position(id.Pos()).Line, id.Name,
				types.TypeString(inst.TypeArgs.At(0), local),
				types.TypeString(inst.Type, local))
		}
	}
	// end::instances[]

	// tag::instantiate[]
	box := pkg.Scope().Lookup("Box").Type()
	for _, arg := range []types.Type{
		types.Typ[types.Int], types.Typ[types.String],
	} {
		t, err := types.Instantiate(nil, box,
			[]types.Type{arg}, true)
		if err == nil {
			fmt.Fprintln(w, types.TypeString(t, local))
			continue
		}
		if bad, ok := errors.AsType[*types.ArgumentError](err); ok {
			fmt.Fprintf(w, "argument %d: ", bad.Index)
		}
		fmt.Fprintln(w, err)
	}
	// end::instantiate[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
