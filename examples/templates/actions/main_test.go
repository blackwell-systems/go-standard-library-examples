package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"text/template"
)

func TestRender(t *testing.T) {
	for _, c := range []struct {
		names []string
		want  string
	}{
		{[]string{"Ada", "Lin"}, "team: [Ada/team] [Lin/team]\n"},
		{nil, "team: empty\n"},
	} {
		var b bytes.Buffer
		if err := render(&b, report{"team", c.names}); err != nil || b.String() != c.want {
			t.Fatal(b.String(), err)
		}
	}
}

func TestActions(t *testing.T) {
	for _, c := range []struct {
		source string
		data   any
		want   string
	}{
		{`a {{- /* trim */ -}} b`, nil, "ab"},
		{`{{with .}}{{.}}{{else}}empty{{end}}`, "", "empty"},
		{`{{with .}}{{.}}{{else}}empty{{end}}`, "red", "red"},
		{`{{range $k,$v := .}}{{$k}}={{$v}};{{end}}`, map[string]int{"z": 2, "a": 1}, "a=1;z=2;"},
		{`{{$v := "outer"}}{{with "inner"}}{{$v := .}}{{$v}}{{end}}/{{$v}}`, nil, "inner/outer"},
		{`{{$v := "outer"}}{{with "inner"}}{{$v = .}}{{end}}{{$v}}`, nil, "inner"},
		{`{{define "part"}}{{.}}/{{$}}{{end}}{{template "part" "child"}}`, "parent", "child/child"},
		{`{{if eq . "a"}}A{{else if eq . "b"}}B{{end}}`, "b", "B"},
		{`{{with .x}}x{{else with .y}}{{.}}{{end}}`, map[string]int{"y": 5}, "5"},
		{`{{range .}}{{if eq . "skip"}}{{continue}}{{end}}{{if eq . "stop"}}{{break}}{{end}}{{.}}{{end}}`, []string{"a", "skip", "b", "stop", "c"}, "ab"},
	} {
		p, err := template.New("x").Parse(c.source)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		if err := p.Execute(&b, c.data); err != nil || b.String() != c.want {
			t.Fatal(c.source, b.String(), err)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriterError(t *testing.T) {
	if err := render(failingWriter{}, report{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}
