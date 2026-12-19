package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"testing/fstest"
	"text/template"
)

func TestVariants(t *testing.T) {
	base, other, err := variants()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		p    *template.Template
		want string
	}{{base, "base:oak\n"}, {other, "variant:oak\n"}, {base, "base:oak\n"}} {
		var b bytes.Buffer
		if err := c.p.Execute(&b, "oak"); err != nil || b.String() != c.want {
			t.Fatal(b.String(), err)
		}
	}
	if base.Lookup("heading") == nil || other.Lookup("heading") == nil {
		t.Fatal("missing named template")
	}
}

func TestParseFSBasename(t *testing.T) {
	f := fstest.MapFS{
		"a/item.tmpl": {Data: []byte("first")},
		"b/item.tmpl": {Data: []byte("second")},
	}
	for _, c := range []struct {
		paths []string
		want  string
	}{{[]string{"a/item.tmpl", "b/item.tmpl"}, "second"}, {[]string{"b/item.tmpl", "a/item.tmpl"}, "first"}} {
		p, err := template.ParseFS(f, c.paths...)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := p.Execute(&b, nil); err != nil || b.String() != c.want || p.Name() != "item.tmpl" || len(p.Templates()) != 1 {
			t.Fatal(b.String(), p.Name(), err)
		}
	}
}

func TestEmptyDefinition(t *testing.T) {
	p, err := template.New("page").Parse(`{{define "part"}}oak{{end}}{{template "part" .}}`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Parse(`{{define "part"}} {{/* comment */}} {{end}}`); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := p.Execute(&b, nil); err != nil || b.String() != "oak" {
		t.Fatal(b.String(), err)
	}
}

func TestMissingKeys(t *testing.T) {
	for _, c := range []struct {
		option, source, want string
		fail                 bool
	}{
		{"missingkey=default", `prefix:{{.missing}}`, "prefix:<no value>", false},
		{"missingkey=zero", `prefix:{{.missing}}`, "prefix:0", false},
		{"missingkey=error", `prefix:{{.missing}}`, "prefix:", true},
		{"missingkey=error", `prefix:{{index . "missing"}}`, "prefix:0", false},
	} {
		p, err := template.New("page").Option(c.option).Parse(c.source)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		err = p.Execute(&b, map[string]int{})
		var execErr template.ExecError
		if (err != nil) != c.fail || errors.As(err, &execErr) != c.fail || b.String() != c.want {
			t.Fatal(c.option, c.source, b.String(), err)
		}
	}
}

func TestMust(t *testing.T) {
	if p := template.Must(template.New("valid").Parse("oak")); p == nil {
		t.Fatal("nil template")
	}
	defer func() {
		if recover() == nil {
			t.Error("expected initialization panic")
		}
	}()
	template.Must(template.New("invalid").Parse("{{"))
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestDeliveryError(t *testing.T) {
	if err := run(failingWriter{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}
