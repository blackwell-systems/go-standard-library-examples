package main

import (
	"bytes"
	"errors"
	"html/template"
	"io"
	"os"
	"strings"
	"testing"
	text "text/template"
)

func TestContexts(t *testing.T) {
	var b bytes.Buffer
	if err := render(&b, "A&B"); err != nil {
		t.Fatal(err)
	}
	golden, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	fragments, err := os.ReadFile("testdata/context-fragments.txt")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(fragments), "\n"), "\n")
	if len(lines) != 3 || strings.Join(lines, "")+"\n" != string(golden) {
		t.Fatalf("display fragments do not match golden: %q", fragments)
	}
	if !bytes.Equal(b.Bytes(), golden) {
		t.Fatalf("rendered %q, want %q", b.String(), golden)
	}
}

func TestTextComparison(t *testing.T) {
	p, err := text.New("p").Parse(`<p>{{.}}</p>`)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := p.Execute(&b, "A&B"); err != nil || b.String() != "<p>A&B</p>" {
		t.Fatal(b.String(), err)
	}
}

func TestBranchContext(t *testing.T) {
	raw, err := os.ReadFile("testdata/branch.txt")
	if err != nil {
		t.Fatal(err)
	}
	source := strings.TrimSuffix(string(raw), "\n")
	if !strings.HasSuffix(source, "{{.}}") {
		t.Fatal("expected a following action in the printed source")
	}
	for _, input := range []string{source, strings.TrimSuffix(source, "{{.}}")} {
		p, err := template.New("p").Parse(input)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		err = p.Execute(&b, true)
		var escapeErr *template.Error
		if !errors.As(err, &escapeErr) || escapeErr.ErrorCode != template.ErrBranchEnd || b.Len() != 0 {
			t.Fatalf("%q: %q %v", input, b.String(), err)
		}
	}
}

func TestRuntimeError(t *testing.T) {
	stop := errors.New("stop")
	p, err := template.New("p").Funcs(template.FuncMap{
		"stop": func() (string, error) { return "", stop },
	}).Parse(`<p>prefix {{stop}}</p>`)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	err = p.Execute(&b, nil)
	var execErr text.ExecError
	if !errors.Is(err, stop) || !errors.As(err, &execErr) || b.String() != "<p>prefix " {
		t.Fatal(b.String(), err)
	}
}

func TestLifecycle(t *testing.T) {
	p, err := template.New("p").Parse(`<p>{{.}}</p>`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Clone(); err != nil {
		t.Fatal(err)
	}
	if err := p.Execute(io.Discard, "oak"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Clone(); err == nil {
		t.Fatal("clone after execution succeeded")
	}
	if _, err := p.Parse("new"); err == nil {
		t.Fatal("parse after execution succeeded")
	}
}

func TestTrustedConstant(t *testing.T) {
	p, err := template.New("p").Parse(`<p>{{.}}</p>`)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		value any
		want  string
	}{
		{"<em>oak</em>", "<p>&lt;em&gt;oak&lt;/em&gt;</p>"},
		{template.HTML("<em>oak</em>"), "<p><em>oak</em></p>"},
	} {
		var b bytes.Buffer
		if err := p.Execute(&b, c.value); err != nil || b.String() != c.want {
			t.Fatal(b.String(), err)
		}
	}
}
