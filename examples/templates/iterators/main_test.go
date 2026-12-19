package main

import (
	"bytes"
	"errors"
	"iter"
	"reflect"
	"testing"
	"text/template"
)

func TestProducer(t *testing.T) {
	var seen []string
	for k, v := range pairs() {
		seen = append(seen, k)
		if v != 10 {
			t.Fatal(v)
		}
		break
	}
	if !reflect.DeepEqual(seen, []string{"oak"}) {
		t.Fatal(seen)
	}
	calls := 0
	pairs()(func(k string, v int) bool {
		calls++
		return false
	})
	if calls != 1 {
		t.Fatal(calls)
	}
}

func TestIntegerRange(t *testing.T) {
	for _, c := range []struct {
		data int
		want string
	}{{3, "[0:0][1:1][2:2]"}, {0, "empty=0"}, {-2, "empty=-2"}} {
		var b bytes.Buffer
		err := render(&b, `{{range $v := .}}[{{$v}}:{{.}}]{{else}}empty={{.}}{{end}}`, c.data)
		if err != nil || b.String() != c.want {
			t.Fatal(c, b.String(), err)
		}
	}
}

func values(yield func(string) bool) {
	for _, v := range []string{"oak", "elm"} {
		if !yield(v) {
			return
		}
	}
}

func TestVariableEnvironment(t *testing.T) {
	for _, c := range []struct {
		data         any
		source, want string
	}{
		{iter.Seq[string](values), `{{range .}}[{{.}}]{{end}}`, "[oak][elm]"},
		{iter.Seq[string](values), `{{range $v := .}}[{{$v}}:{{.}}]{{end}}`, "[oak:oak][elm:elm]"},
		{pairs(), `{{range .}}[{{.}}]{{end}}`, "[oak][elm]"},
		{pairs(), `{{range $v := .}}[{{$v}}:{{.}}]{{end}}`, "[oak:oak][elm:elm]"},
		{pairs(), `{{range $k,$v := .}}[{{$k}},{{$v}}:{{.}}]{{end}}`, "[oak,10:10][elm,11:11]"},
		{pairs(), `{{$v := ""}}{{range $v = .}}[{{$v}}:{{.}}]{{end}}/{{$v}}`, "[oak:oak][elm:elm]/elm"},
	} {
		var b bytes.Buffer
		if err := render(&b, c.source, c.data); err != nil || b.String() != c.want {
			t.Fatal(c.source, b.String(), err)
		}
	}
}

func TestTooManyVariables(t *testing.T) {
	for _, data := range []any{3, iter.Seq[string](values)} {
		var b bytes.Buffer
		if err := render(&b, `{{range .}}{{.}}{{end}}`, data); err != nil || b.Len() == 0 {
			t.Fatal("positive control", b.String(), err)
		}
		b.Reset()
		err := render(&b, `{{range $k,$v := .}}{{$k}}{{$v}}{{end}}`, data)
		var execErr template.ExecError
		if !errors.As(err, &execErr) || b.Len() != 0 {
			t.Fatal(b.String(), err)
		}
	}
}

func TestBreakAndContinue(t *testing.T) {
	calls := 0
	seq := iter.Seq[int](func(yield func(int) bool) {
		for i := 0; i < 5; i++ {
			calls++
			if !yield(i) {
				return
			}
		}
	})
	var b bytes.Buffer
	err := render(&b, `{{range .}}{{if eq . 0}}{{continue}}{{end}}{{if eq . 2}}{{break}}{{end}}[{{.}}]{{end}}`, seq)
	if err != nil || b.String() != "[1]" || calls != 3 {
		t.Fatal(b.String(), calls, err)
	}
}

func TestEmptyIterators(t *testing.T) {
	for _, seq := range []any{
		iter.Seq[string](func(func(string) bool) {}),
		iter.Seq2[string, int](func(func(string, int) bool) {}),
	} {
		var b bytes.Buffer
		data := struct {
			Label string
			Seq   any
		}{"root", seq}
		err := render(&b, `{{range .Seq}}unexpected{{else}}{{.Label}}{{end}}`, data)
		if err != nil || b.String() != "root" {
			t.Fatal(b.String(), err)
		}
	}
}

func TestRun(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil || b.String() != "[0][1][2]\noak=10;elm=11;\n" {
		t.Fatal(b.String(), err)
	}
}
