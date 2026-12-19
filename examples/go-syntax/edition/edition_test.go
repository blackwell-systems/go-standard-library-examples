package edition

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/scanner"
	"go/token"
	"strings"
	"testing"
)

// tag::token-end[]
func TestTokenEnd(t *testing.T) {
	for _, tc := range []struct {
		src, lit string
		kind     token.Token
		width    int
	}{
		{"`a\r\nb`", "`a\nb`", token.STRING, 6},
		{"x\n", "\n", token.SEMICOLON, 1},
		{"x", "\n", token.SEMICOLON, 0},
		{";", ";", token.SEMICOLON, 1},
	} {
		set := token.NewFileSet()
		f := set.AddFile("p.go", -1, len(tc.src))
		var s scanner.Scanner
		s.Init(f, []byte(tc.src), nil, 0)
		pos, kind, lit := s.Scan()
		if kind == token.IDENT {
			pos, kind, lit = s.Scan()
		}
		if kind != tc.kind || lit != tc.lit ||
			int(s.End()-pos) != tc.width || s.ErrorCount != 0 {
			t.Fatalf("input %q: %v %q width %d", tc.src,
				kind, lit, s.End()-pos)
		}
	}
}

// end::token-end[]

func TestLiteralEnd(t *testing.T) {
	const src = "`a\r\nb`"
	e, err := parser.ParseExpr(src)
	if err != nil {
		t.Fatal(err)
	}
	lit := e.(*ast.BasicLit)
	if len(lit.Value) != 5 || int(lit.ValueEnd-lit.ValuePos) != 6 || lit.End() != lit.ValueEnd {
		t.Fatalf("literal %q, range %d", lit.Value, lit.End()-lit.Pos())
	}
}

// tag::directive-args[]
func TestDirectiveArgs(t *testing.T) {
	const line = `//go:generate tool "two words"`
	const start token.Pos = 10
	d, ok := ast.ParseDirective(start, line)
	if !ok || d.Tool != "go" || d.Name != "generate" ||
		d.Slash != start {
		t.Fatalf("directive: %+v", d)
	}
	a, err := d.ParseArgs()
	if err != nil || len(a) != 2 {
		t.Fatalf("args: %v %v", a, err)
	}
	if a[0].Arg != "tool" || a[1].Arg != "two words" ||
		a[0].Pos != start+token.Pos(strings.Index(line, "tool")) ||
		a[1].Pos != start+token.Pos(strings.Index(line, `"`)) {
		t.Fatalf("args: %v", a)
	}
	bad, ok := ast.ParseDirective(start, `//go:generate "oops`)
	if !ok {
		t.Fatal("expected recognized directive")
	}
	if _, err := bad.ParseArgs(); err == nil {
		t.Fatal("malformed arguments accepted")
	}
}

// end::directive-args[]

func TestAncestorContext(t *testing.T) {
	root, err := parser.ParseExpr("f(x, g(y))")
	if err != nil {
		t.Fatal(err)
	}
	var retained []ast.Node
	var leaves []string
	ast.PreorderStack(root, nil, func(n ast.Node, stack []ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			leaves = append(leaves, id.Name)
			if id.Name == "y" {
				retained = append([]ast.Node(nil), stack...)
			}
		}
		return true
	})
	if strings.Join(leaves, ",") != "f,x,g,y" || len(retained) != 2 || retained[0] != root {
		t.Fatalf("leaves %v, ancestors %v", leaves, retained)
	}
	inner := root.(*ast.CallExpr).Args[1]
	if retained[1] != inner {
		t.Fatal("wrong inner ancestor")
	}
}

func TestPrinterSourcePosition(t *testing.T) {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "original.go", "package p\n\nvar x = 1\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cfg := printer.Config{Mode: printer.SourcePos, Tabwidth: 8}
	if err := cfg.Fprint(&out, set, f); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "//line original.go:1") {
		t.Fatalf("missing source directive: %s", out.String())
	}
}
