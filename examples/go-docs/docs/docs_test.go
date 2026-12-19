package docs

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const source = `// Package sample tracks a count.
package sample
// Counter stores an integer.
type Counter struct{ n int }
// New constructs a Counter.
func New() *Counter { return &Counter{} }
// Value returns the current count.
func (c *Counter) Value() int { return c.n }
func hidden() {}
`

// tag::extract-package[]
func extract(src string, mode doc.Mode) (
	*doc.Package, *ast.File, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "sample.go", src,
		parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}
	pkg, err := doc.NewFromFiles(set, []*ast.File{file},
		"example.test/sample", mode)
	return pkg, file, err
}

// end::extract-package[]

func TestDocumentationAssociation(t *testing.T) {
	pkg, file, err := extract(source, doc.PreserveAST)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Name != "sample" || pkg.ImportPath != "example.test/sample" || len(pkg.Types) != 1 || len(pkg.Funcs) != 0 {
		t.Fatalf("package %v", pkg.Name)
	}
	typ := pkg.Types[0]
	if typ.Name != "Counter" || len(typ.Funcs) != 1 || typ.Funcs[0].Name != "New" || len(typ.Methods) != 1 || typ.Methods[0].Name != "Value" {
		t.Fatalf("type %v", typ)
	}
	for _, name := range []string{"New", "Value"} {
		var found bool
		for _, decl := range file.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && f.Name.Name == name && f.Body != nil {
				found = true
			}
		}
		if !found {
			t.Fatalf("retained body %s missing", name)
		}
	}
}

// tag::extract-examples[]
func TestExampleOutput(t *testing.T) {
	src := `package sample_test
func ExampleCounter_value() {
 // Output: 0
}
func ExampleCounter_empty() {
 // Output:
}
func ExampleCounter_order() {
 // Unordered output: b
 // a
}`
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "sample_test.go", src,
		parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	examples := doc.Examples(file)
	if len(examples) != 3 {
		t.Fatal("expected three examples")
	}
	if examples[0].Name != "Counter_empty" ||
		!examples[0].EmptyOutput || !examples[1].Unordered ||
		strings.TrimSpace(examples[2].Output) != "0" {
		t.Fatal("unexpected example metadata")
	}
}

// end::extract-examples[]

func TestSynopsis(t *testing.T) {
	pkg, _, err := extract(source, doc.PreserveAST)
	if err != nil {
		t.Fatal(err)
	}
	if got := pkg.Synopsis("A Counter stores a value. It can change."); got != "A Counter stores a value." {
		t.Fatalf("synopsis %q", got)
	}
}
