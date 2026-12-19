package main

import (
	"bytes"
	"errors"
	"testing"
	"text/template"
)

func TestPipeline(t *testing.T) {
	var b bytes.Buffer
	if err := render(&b, "right"); err != nil || b.String() != "left:right\n" {
		t.Fatal(b.String(), err)
	}
}

func TestEvaluation(t *testing.T) {
	for _, c := range []struct {
		source, want string
		calls        int
	}{
		{`{{and false (tick)}}`, "false", 0},
		{`{{or "ok" (tick)}}`, "ok", 0},
		{`{{eq "a" "a" (tick)}}`, "true", 1},
	} {
		n := 0
		p, err := template.New("x").Funcs(template.FuncMap{
			"tick": func() string { n++; return "b" },
		}).Parse(c.source)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := p.Execute(&b, nil); err != nil || b.String() != c.want || n != c.calls {
			t.Fatal(c.source, b.String(), n, err)
		}
	}
}

func TestFunctionError(t *testing.T) {
	stop := errors.New("stop")
	p, err := template.New("pair").Funcs(template.FuncMap{
		"stop": func() (string, error) { return "unused", stop },
	}).Parse(`prefix:{{stop}}suffix`)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	err = p.Execute(&b, nil)
	var execErr template.ExecError
	if !errors.Is(err, stop) || !errors.As(err, &execErr) || execErr.Name != "pair" || b.String() != "prefix:" {
		t.Fatal(b.String(), err)
	}
}
