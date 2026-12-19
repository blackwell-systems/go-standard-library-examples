package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestOutput(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	const want = "name: alpha (*main.record)\n" +
		"original: [alpha beta], clone: [gamma beta] (main.Labels)\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}

func TestTypeContracts(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want string
	}{
		{"pointer", "type R int; func (*R) M() {}; var _ interface{ M() } = (*R)(nil)", ""},
		{"value", "type R int; func (*R) M() {}; var _ interface{ M() } = R(0)", "pointer receiver"},
		{"approximation", "type N int; func f[T ~int](T) {}; func g() { f(N(1)) }", ""},
		{"exact", "type N int; func f[T int](T) {}; func g() { f(N(1)) }", "does not satisfy int"},
		{"comparable-any", "func f[T comparable](T) {}; func g() { f[any](1) }", ""},
		{"comparable-slice", "func f[T comparable](T) {}; func g() { f([]int{}) }", "does not satisfy comparable"},
		{"constraint-value", "var x interface{ ~int }", "outside a type constraint"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "sample.go", "package sample\n"+tc.src, 0)
			if err != nil {
				t.Fatal(err)
			}
			conf := types.Config{}
			_, err = conf.Check("sample", fs, []*ast.File{file}, nil)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("unexpected type-check failure: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("type check: %v, want diagnostic containing %q", err, tc.want)
			}
		})
	}
}

func equal[T comparable](a, b T) bool { return a == b }

func TestComparableRuntimeBoundary(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected comparison panic")
		}
	}()
	_ = equal[any]([]int{1}, []int{1})
}

func TestInterfaceIdentity(t *testing.T) {
	const src = "package sample\n" +
		"type A interface{ M() }; type B interface{ M() }; " +
		"var x interface{ M() }; var y interface{ M() }"
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "sample.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{}
	pkg, err := conf.Check("sample", fs, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	a := pkg.Scope().Lookup("A").Type()
	b := pkg.Scope().Lookup("B").Type()
	x := pkg.Scope().Lookup("x").Type()
	y := pkg.Scope().Lookup("y").Type()
	if types.Identical(a, b) || !types.AssignableTo(a, b) ||
		!types.Identical(x, y) {
		t.Fatal("named and unnamed interface identities differ")
	}
}
