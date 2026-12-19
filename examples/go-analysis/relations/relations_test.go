package relations

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func fixture(t *testing.T) *types.Package {
	t.Helper()
	const src = `package p
 type A int
 type B int
 type Alias = A
 type Meter int
 func (Meter) Read() int { return 0 }
 func (*Meter) Reset() {}
 type Reader interface { Read() int }
 type Resetter interface { Reset() }
 `
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	cfg := types.Config{GoVersion: "go1.23"}
	pkg, err := cfg.Check("example.test/p", set, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

// tag::type-relationships[]
func TestTypeRelations(t *testing.T) {
	scope := fixture(t).Scope()
	a := scope.Lookup("A").Type()
	b := scope.Lookup("B").Type()
	alias := scope.Lookup("Alias").Type()
	if types.Identical(a, b) || types.AssignableTo(a, b) {
		t.Fatal("defined types are distinct")
	}
	if !types.Identical(a.Underlying(), b.Underlying()) ||
		!types.ConvertibleTo(a, b) || !types.Identical(a, alias) {
		t.Fatal("underlying type, conversion or alias mismatch")
	}
}

// end::type-relationships[]

// tag::method-set-relationships[]
func TestMethodSets(t *testing.T) {
	scope := fixture(t).Scope()
	value := scope.Lookup("Meter").Type()
	ptr := types.NewPointer(value)
	readerType := scope.Lookup("Reader").Type()
	reader := readerType.Underlying().(*types.Interface)
	resetType := scope.Lookup("Resetter").Type()
	resetter := resetType.Underlying().(*types.Interface)
	if !types.Implements(value, reader) ||
		!types.Implements(ptr, reader) ||
		types.Implements(value, resetter) ||
		!types.Implements(ptr, resetter) {
		t.Fatal("method set mismatch")
	}
	if types.NewMethodSet(value).Len() != 1 ||
		types.NewMethodSet(ptr).Len() != 2 {
		t.Fatal("unexpected method counts")
	}
}

// end::method-set-relationships[]

// tag::exact-constant[]
func TestConstantExtraction(t *testing.T) {
	const literal = "18446744073709551616"
	n := constant.MakeFromLiteral(literal, token.INT, 0)
	if n.Kind() != constant.Int || n.ExactString() != literal {
		t.Fatal("exact representation lost")
	}
	if _, ok := constant.Uint64Val(n); ok {
		t.Fatal("overflow reported exact")
	}
	small := constant.MakeFromLiteral("42", token.INT, 0)
	if v, ok := constant.Int64Val(small); !ok || v != 42 {
		t.Fatal("small integer")
	}
	bad := constant.MakeFromLiteral("not-a-number", token.INT, 0)
	if bad.Kind() != constant.Unknown {
		t.Fatal("invalid literal")
	}
}

// end::exact-constant[]
