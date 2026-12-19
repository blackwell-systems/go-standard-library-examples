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
	const want = "named: [8 5], alias: [8 5], other: [8 5]\n" +
		"converted field: 7\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}

func TestTypeRelations(t *testing.T) {
	const prefix = "package sample\n"
	for _, tc := range []struct {
		name string
		src  string
		want string
	}{
		{"alias", "type A int; type B = A; var x A; var y B = x", ""},
		{"defined", "type A int; type B int; var x A; var y B = x", "as B value"},
		{"unnamed", "type A []int; var x A; var y []int = x", ""},
		{"struct", "var x struct{ N int }; var y struct{ N int } = x", ""},
		{"tags", "var x struct{ N int `a` }; var y struct{ N int `b` } = x", "as struct{N int"},
		{"tag-conversion", "var x struct{ N int `a` }; var y = struct{ N int `b` }(x)", ""},
		{"nested", "type A int; type B int; var x []A; var y []B = x", "as []B value"},
		{"nested-conversion", "type A int; type B int; var x []A; var y = []B(x)", "cannot convert x"},
		{"constant", "type A int; const x = 7; var y A = x", ""},
		{"typed", "type A int; var x int = 7; var y A = x", "as A value"},
		{"channel", "var x chan int; var y <-chan int = x", ""},
		{"array", "var x [2]int; var y [3]int = x", "as [3]int value"},
		{"function-names", "var x func(a int); var y func(b int) = x", ""},
		{"variadic", "var x func(...int); var y func([]int) = x", "as func([]int) value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "sample.go", prefix+tc.src, 0)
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

func TestIdentity(t *testing.T) {
	const src = "package sample\n" +
		"type A []int; type B []int; type Alias = A; " +
		"var raw []int; var x struct{ N int `a` }; " +
		"var y struct{ N int `b` }"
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
	for _, tc := range []struct {
		a, b                       string
		identical, assign, convert bool
	}{
		{"A", "Alias", true, true, true},
		{"A", "B", false, false, true},
		{"A", "raw", false, true, true},
		{"x", "y", false, false, true},
	} {
		t.Run(tc.a+"/"+tc.b, func(t *testing.T) {
			a := pkg.Scope().Lookup(tc.a).Type()
			b := pkg.Scope().Lookup(tc.b).Type()
			if types.Identical(a, b) != tc.identical ||
				types.AssignableTo(a, b) != tc.assign ||
				types.ConvertibleTo(a, b) != tc.convert {
				t.Fatalf("unexpected relations for %s and %s", a, b)
			}
		})
	}
}
