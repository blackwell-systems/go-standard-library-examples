package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"hash/maphash"
	"io"
	"os"
)

const src = `package p

type A int
type B int
type Alias = A

var x struct {
	V int "json:\"x\""
}
var y struct {
	V int "json:\"y\""
}
`

// tag::type-hash[]
type typeSet struct {
	policy  maphash.Hasher[types.Type]
	seed    maphash.Seed
	buckets map[uint64][]types.Type
}

func (s *typeSet) add(t types.Type) bool {
	var h maphash.Hash
	h.SetSeed(s.seed)
	s.policy.Hash(&h, t)
	sum := h.Sum64()
	for _, old := range s.buckets[sum] {
		if s.policy.Equal(old, t) {
			return false
		}
	}
	s.buckets[sum] = append(s.buckets[sum], t)
	return true
}

// end::type-hash[]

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
	for _, policy := range []maphash.Hasher[types.Type]{
		types.Hasher{}, types.HasherIgnoreTags{},
	} {
		set := typeSet{policy, maphash.MakeSeed(),
			make(map[uint64][]types.Type)}
		fmt.Fprintf(w, "%T added", policy)
		for _, name := range []string{"A", "Alias", "B", "x", "y"} {
			t := pkg.Scope().Lookup(name).Type()
			if set.add(t) {
				fmt.Fprint(w, " ", name)
			}
		}
		fmt.Fprintln(w, " in", len(set.buckets), "buckets")
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
