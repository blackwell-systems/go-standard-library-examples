package main

import (
	"bytes"
	"errors"
	"html/template"
	"io"
	"strings"
	"testing"
	text "text/template"
)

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
	source := `{{if .}}<a title="{{end}}{{.}}`
	for _, input := range []string{source, strings.TrimSuffix(source, "{{.}}")} {
		p, err := template.New("p").Parse(input)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		err = p.Execute(&b, strings.HasSuffix(input, "{{.}}"))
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

func TestNilAndMissing(t *testing.T) {
	for _, data := range []any{nil, map[string]any{}} {
		var b bytes.Buffer
		p := template.Must(template.New("p").Parse(`<p>{{.x}}</p>`))
		if err := p.Execute(&b, data); err != nil || b.String() != "<p></p>" {
			t.Fatal(b.String(), err)
		}
	}
}

func TestURLSchemes(t *testing.T) {
	for address, kept := range map[string]bool{
		"http://example.com": true, "HTTPS://example.com": true,
		"mailto:a@example.com": true, "//example.com/a": true,
		"tel:123": false, "data:,x": false,
	} {
		var b bytes.Buffer
		p := template.Must(template.New("p").Parse(`<a href="{{.}}">`))
		if err := p.Execute(&b, address); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(b.String(), "ZgotmplZ") == kept {
			t.Error(address, b.String())
		}
	}
}

func TestDefinitionsOnlyRoot(t *testing.T) {
	p := template.Must(template.New("p").Parse(`{{define "a"}}x{{end}}`))
	var b bytes.Buffer
	if err := p.Execute(&b, nil); err != nil || b.Len() != 0 {
		t.Fatal(b.String(), err)
	}
}
