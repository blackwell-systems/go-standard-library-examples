package syntax

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"strings"
	"testing"
)

// tag::source-span[]
func span(set *token.FileSet, file *token.File, src []byte,
	start, end token.Pos) (string, bool) {
	if set.File(start) != file || set.File(end) != file ||
		end < start || file.Size() != len(src) {
		return "", false
	}
	return string(src[file.Offset(start):file.Offset(end)]), true
}

// end::source-span[]

func TestOriginalAndAdjustedPositions(t *testing.T) {
	src := []byte("package p\n//line virtual.go:20:5\nvar café = 1\n")
	set := token.NewFileSet()
	tree, err := parser.ParseFile(set, "physical.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	file := set.File(tree.Pos())
	id := tree.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Names[0]
	raw, ok := span(set, file, src, id.Pos(), id.End())
	if !ok || raw != "café" {
		t.Fatalf("span %q %t", raw, ok)
	}
	actual := set.PositionFor(id.Pos(), false)
	adjusted := set.PositionFor(id.Pos(), true)
	if actual.Line != 3 || actual.Column != 5 || actual.Offset != strings.Index(string(src), "café") || adjusted.Line != 20 || adjusted.Column != 9 || adjusted.Filename != "virtual.go" {
		t.Fatalf("positions %v %v", actual, adjusted)
	}
	other := set.AddFile("other.go", -1, 4)
	if _, ok := span(set, file, src, other.Pos(0), other.Pos(1)); ok {
		t.Fatal("foreign file accepted")
	}
}

// tag::semicolon-observation[]
func TestSemicolonOrigins(t *testing.T) {
	src := []byte("x;\ny\n")
	set := token.NewFileSet()
	file := set.AddFile("tokens.go", -1, len(src))
	var s scanner.Scanner
	s.Init(file, src, nil, 0)
	var semi []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.SEMICOLON {
			semi = append(semi, lit)
		}
	}
	if s.ErrorCount != 0 || strings.Join(semi, "|") != ";|\n" {
		t.Fatalf("semicolons %q", semi)
	}
}

// end::semicolon-observation[]

func TestPartialSyntax(t *testing.T) {
	set := token.NewFileSet()
	tree, err := parser.ParseFile(set, "bad.go", "package p\nvar x =\n", parser.AllErrors|parser.SkipObjectResolution)
	if err == nil || tree == nil {
		t.Fatalf("expected partial tree and error: %v", err)
	}
	var bad bool
	ast.Inspect(tree, func(n ast.Node) bool {
		if _, ok := n.(*ast.BadExpr); ok {
			bad = true
		}
		return true
	})
	if !bad {
		t.Fatal("missing bad expression")
	}
	if _, err := parser.ParseFile(set, "valid.go", "package p\nvar x int = \"bad\"\n", parser.SkipObjectResolution); err != nil {
		t.Fatal(err)
	}
}
