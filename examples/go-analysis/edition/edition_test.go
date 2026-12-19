package edition

import (
	"errors"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"hash/maphash"
	"io"
	"testing"
)

func checked(t *testing.T) *types.Package {
	t.Helper()
	const src = `package p
 type A int
 type B int
 type Alias = A
 type X struct { V int }
 type Y struct { V int }
 type Both struct { X; Y }
 type Box[T ~int] struct { Value T }
 `
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	cfg := types.Config{GoVersion: "go1.27"}
	pkg, err := cfg.Check("example.test/p", set, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

// tag::type-hash[]
func TestTypeHash(t *testing.T) {
	scope := checked(t).Scope()
	a, b := scope.Lookup("A").Type(), scope.Lookup("B").Type()
	alias := scope.Lookup("Alias").Type()
	seed := maphash.MakeSeed()
	hasher := types.Hasher{}
	sum := func(typ types.Type) uint64 {
		var h maphash.Hash
		h.SetSeed(seed)
		hasher.Hash(&h, typ)
		return h.Sum64()
	}
	if !hasher.Equal(a, alias) || sum(a) != sum(alias) ||
		hasher.Equal(a, b) {
		t.Fatal("type identity or hash mismatch")
	}
}

// end::type-hash[]

func TestTagsAndHash(t *testing.T) {
	field := types.NewField(token.NoPos, nil, "V", types.Typ[types.Int], false)
	x := types.NewStruct([]*types.Var{field}, []string{`json:"x"`})
	y := types.NewStruct([]*types.Var{field}, []string{`json:"y"`})
	if (types.Hasher{}).Equal(x, y) {
		t.Fatal("tags were ignored by strict relation")
	}
	hasher := types.HasherIgnoreTags{}
	seed := maphash.MakeSeed()
	sum := func(typ types.Type) uint64 {
		var h maphash.Hash
		h.SetSeed(seed)
		hasher.Hash(&h, typ)
		return h.Sum64()
	}
	if !hasher.Equal(x, y) || sum(x) != sum(y) {
		t.Fatal("tag-ignoring relation mismatch")
	}
}

// tag::string-constant-length[]
func TestStringLen(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want int64
	}{{"abc", 3}, {"é", 2}, {"日本", 6}} {
		got := constant.StringLen(constant.MakeString(tc.s))
		if got != tc.want {
			t.Fatalf("%q length %d", tc.s, got)
		}
	}
	if constant.StringLen(constant.MakeUnknown()) != 0 {
		t.Fatal("unknown length")
	}
	defer func() {
		if recover() == nil {
			t.Error("integer did not panic")
		}
	}()
	constant.StringLen(constant.MakeInt64(1))
}

// end::string-constant-length[]

func TestSelectionAndInstantiation(t *testing.T) {
	pkg := checked(t)
	both := pkg.Scope().Lookup("Both").Type()
	if _, ok := types.LookupSelection(both, true, pkg, "V"); ok {
		t.Fatal("ambiguous field was selected")
	}
	box := pkg.Scope().Lookup("Box").Type()
	if _, err := types.Instantiate(nil, box, []types.Type{types.Typ[types.Int]}, true); err != nil {
		t.Fatal(err)
	}
	_, err := types.Instantiate(nil, box, []types.Type{types.Typ[types.String]}, true)
	var arg *types.ArgumentError
	if !errors.As(err, &arg) || arg.Index != 0 {
		t.Fatalf("constraint failure: %v", err)
	}
}

func TestTargetSizesAndLookup(t *testing.T) {
	wide := types.SizesFor("gc", "amd64")
	narrow := types.SizesFor("gc", "386")
	if wide == nil || narrow == nil || wide.Sizeof(types.Typ[types.Int]) != 8 || narrow.Sizeof(types.Typ[types.Int]) != 4 {
		t.Fatal("unexpected target integer sizes")
	}
	refused := errors.New("lookup refused")
	var requested string
	lookup := func(path string) (io.ReadCloser, error) {
		requested = path
		return nil, refused
	}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", lookup)
	if _, err := imp.Import("example.test/dependency"); err == nil || requested != "example.test/dependency" || !errors.Is(err, refused) {
		t.Fatalf("lookup %q: %v", requested, err)
	}
}
