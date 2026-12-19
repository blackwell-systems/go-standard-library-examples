package association

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const src = `// Package counter counts items.
package counter
// Counter stores an item count.
type Counter int
// Value returns the count.
func (c Counter) Value() int { return int(c) }
// hidden is not exported.
func hidden() {}
`
const examples = `package counter_test
func Example() {
 // Output: package
}
func ExampleCounter() {
 // Output: counter
}
func ExampleCounter_Value_small() {
 // Output: 2
}
func ExampleMissing() {
 // Output: ignored
}
`

// tag::associate-examples[]
func load(mode doc.Mode) (*doc.Package, error) {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "counter.go", src,
		parser.ParseComments)
	if err != nil {
		return nil, err
	}
	x, err := parser.ParseFile(set, "counter_test.go", examples,
		parser.ParseComments)
	if err != nil {
		return nil, err
	}
	return doc.NewFromFiles(set, []*ast.File{f, x},
		"example.test/counter", mode)
}

// end::associate-examples[]

func TestAssociation(t *testing.T) {
	p, err := load(doc.PreserveAST)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Examples) != 1 || strings.TrimSpace(p.Examples[0].Output) != "package" || len(p.Types) != 1 {
		t.Fatal("package association")
	}
	typ := p.Types[0]
	if len(typ.Examples) != 1 || strings.TrimSpace(typ.Examples[0].Output) != "counter" || len(typ.Methods) != 1 {
		t.Fatal("type association")
	}
	m := typ.Methods[0]
	if len(m.Examples) != 1 || m.Examples[0].Suffix != "small" || strings.TrimSpace(m.Examples[0].Output) != "2" {
		t.Fatal("method association")
	}
}

// tag::declaration-policy[]
func TestDeclarationPolicy(t *testing.T) {
	public, err := load(doc.PreserveAST)
	if err != nil {
		t.Fatal(err)
	}
	all, err := load(doc.PreserveAST | doc.AllDecls)
	if err != nil {
		t.Fatal(err)
	}
	if len(public.Funcs) != 0 || len(all.Funcs) != 1 ||
		all.Funcs[0].Name != "hidden" {
		t.Fatal("declaration selection mismatch")
	}
}

// end::declaration-policy[]

func TestWrongFileSet(t *testing.T) {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "counter.go", src,
		parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.NewFromFiles(token.NewFileSet(), []*ast.File{f}, "example.test/counter"); err == nil {
		t.Fatal("missing file mapping accepted")
	}
}
