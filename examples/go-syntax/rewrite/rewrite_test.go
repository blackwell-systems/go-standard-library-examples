package rewrite

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const input = `// Package sample reports a count.
package sample

// Keep returns the count.
func Keep() int { return 3 }

// Drop is no longer used.
func Drop() int { return 9 }
`

// tag::remove-declaration[]
func remove(src, name string) ([]byte, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "sample.go", src,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	comments := ast.NewCommentMap(set, file, file.Comments)
	kept := file.Decls[:0]
	for _, decl := range file.Decls {
		if f, ok := decl.(*ast.FuncDecl); ok && f.Name.Name == name {
			continue
		}
		kept = append(kept, decl)
	}
	file.Decls = kept
	file.Comments = comments.Filter(file).Comments()
	var staged bytes.Buffer
	if err := format.Node(&staged, set, file); err != nil {
		return nil, err
	}
	return staged.Bytes(), nil
}

// end::remove-declaration[]

func TestRemoveDeclaration(t *testing.T) {
	out, err := remove(input, "Drop")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte("// Keep returns the count.")) ||
		bytes.Contains(out, []byte("Drop")) || !bytes.Contains(out, []byte("// Package sample reports a count.")) {
		t.Fatalf("comments: %s", out)
	}
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "sample.go", out, parser.ParseComments)
	if err != nil || len(f.Decls) != 1 || f.Decls[0].(*ast.FuncDecl).Name.Name != "Keep" {
		t.Fatalf("unexpected rewritten tree: %v", err)
	}
}

// tag::format-idempotence[]
func TestFormatControl(t *testing.T) {
	raw := []byte("package p\nfunc f( ){ println( 1 ) }\n")
	first, err := format.Source(raw)
	if err != nil {
		t.Fatal(err)
	}
	second, err := format.Source(first)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("controlled formatting is not idempotent")
	}
	invalid := []byte("package p\nfunc {")
	if _, err := format.Source(invalid); err == nil {
		t.Fatal("invalid source accepted")
	}
}

// end::format-idempotence[]

func TestInspectPruning(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "sample.go", input, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var visited []string
	ast.Inspect(f, func(n ast.Node) bool {
		if f, ok := n.(*ast.FuncDecl); ok && f.Name.Name == "Drop" {
			return false
		}
		if id, ok := n.(*ast.Ident); ok {
			visited = append(visited, id.Name)
		}
		return true
	})
	if strings.Join(visited, ",") != "sample,Keep,int" {
		t.Fatalf("visited %v", visited)
	}
}
