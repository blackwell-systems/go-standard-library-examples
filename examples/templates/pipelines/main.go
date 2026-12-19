package main

import (
	"fmt"
	"io"
	"os"
	"text/template"
)

func run(w io.Writer) error {
	// tag::pipeline[]
	funcs := template.FuncMap{
		"join": func(a, b string) string {
			return a + ":" + b
		},
	}
	for _, source := range []string{
		`{{. | join "left"}}`,
		`{{. | join "left" | printf "%q"}}`,
		`{{or "" "fallback"}} {{and "first" .}}`,
		`{{if eq . "wrong" "right"}}one of them{{end}}`,
	} {
		t, err := template.New("pair").Funcs(funcs).Parse(source + "\n")
		if err != nil {
			return err
		}
		if err := t.Execute(w, "right"); err != nil {
			return err
		}
	}
	// end::pipeline[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
