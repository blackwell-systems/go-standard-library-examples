package analysis

import (
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"
)

// tag::check-package[]
func check(src string) (*types.Info, *types.Package, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "p.go", src,
		parser.SkipObjectResolution)
	if err != nil {
		return nil, nil, err
	}
	info := &types.Info{
		Defs: make(map[*ast.Ident]types.Object),
		Uses: make(map[*ast.Ident]types.Object),
	}
	cfg := types.Config{GoVersion: "go1.23"}
	pkg, err := cfg.Check("example.test/p", set,
		[]*ast.File{file}, info)
	return info, pkg, err
}

// end::check-package[]

func TestShadowing(t *testing.T) {
	info, pkg, err := check("package p\nvar x = 1\nfunc f(){ x := 2; _ = x }; func g(){ _ = x }")
	if err != nil {
		t.Fatal(err)
	}
	outer := pkg.Scope().Lookup("x")
	var inner types.Object
	for id, obj := range info.Defs {
		if id.Name == "x" && obj != outer {
			inner = obj
		}
	}
	if inner == nil || inner == outer {
		t.Fatal("expected distinct bindings")
	}
	seen := map[types.Object]int{}
	for id, obj := range info.Uses {
		if id.Name == "x" {
			seen[obj]++
		}
	}
	if seen[outer] != 1 || seen[inner] != 1 {
		t.Fatalf("uses %v", seen)
	}
}

func TestSyntaxVersusTypes(t *testing.T) {
	src := "package p\nvar x int = \"bad\""
	if _, err := parser.ParseFile(token.NewFileSet(), "p.go", src, parser.SkipObjectResolution); err != nil {
		t.Fatal(err)
	}
	if _, _, err := check(src); err == nil {
		t.Fatal("ill-typed package accepted")
	}
}

// tag::target-selection[]
func selected(dir, name, goos string) (bool, error) {
	ctx := build.Default
	ctx.GOOS = goos
	ctx.GOARCH = "amd64"
	ctx.BuildTags = nil
	return ctx.MatchFile(dir, name)
}

// end::target-selection[]

func TestBuildSelection(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"base.go":          "package p\n",
		"service_linux.go": "package p\n",
		"feature.go":       "//go:build special\n\npackage p\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name, os string
		want     bool
	}{
		{"base.go", "linux", true}, {"service_linux.go", "linux", true},
		{"service_linux.go", "windows", false}, {"feature.go", "linux", false},
	} {
		got, err := selected(dir, tc.name, tc.os)
		if err != nil || got != tc.want {
			t.Fatalf("%v: %v %v", tc, got, err)
		}
	}
	e, err := constraint.Parse("//go:build linux && special")
	if err != nil {
		t.Fatal(err)
	}
	if !e.Eval(func(tag string) bool { return tag == "linux" || tag == "special" }) || e.Eval(func(tag string) bool { return tag == "linux" }) {
		t.Fatal("constraint policy")
	}
}
