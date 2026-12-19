package main

import (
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

type Meter struct{ n int }

func (m Meter) Read() int { return m.n }
func (m *Meter) Reset()   { m.n = 0 }

type Resetter interface{ Reset() }

type X struct{ V int }
type Y struct{ V int }
type Both struct {
	X
	Y
}
`

// end::source[]

func load() (*types.Package, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "p.go", src,
		parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var cfg types.Config
	return cfg.Check("example.test/p", set, []*ast.File{file}, nil)
}

func run(w io.Writer) error {
	pkg, err := load()
	if err != nil {
		return err
	}
	// tag::method-set-relationships[]
	meter := pkg.Scope().Lookup("Meter").Type()
	resetter := pkg.Scope().Lookup("Resetter").Type().
		Underlying().(*types.Interface)
	for _, t := range []types.Type{meter, types.NewPointer(meter)} {
		fmt.Fprint(w, types.TypeString(t, types.RelativeTo(pkg)), ":")
		for m := range types.NewMethodSet(t).Methods() {
			fmt.Fprint(w, " ", m.Obj().Name())
		}
		missing, wrong := types.MissingMethod(t, resetter, true)
		fmt.Fprintln(w, "; implements", types.Implements(t, resetter),
			"missing", missing != nil, "wrong type", wrong)
	}
	// end::method-set-relationships[]

	// tag::lookup[]
	lookup := func(typeName, name string, addressable bool) {
		t := pkg.Scope().Lookup(typeName).Type()
		obj, index, indirect := types.LookupFieldOrMethod(
			t, addressable, pkg, name)
		fmt.Fprintf(w, "%s.%s: found=%t index=%v indirect=%t\n",
			typeName, name, obj != nil, index, indirect)
	}
	lookup("Both", "X", false)
	lookup("Both", "V", false)
	lookup("Both", "Z", false)
	lookup("Meter", "Reset", false)
	lookup("Meter", "Reset", true)
	// end::lookup[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
