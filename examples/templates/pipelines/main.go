package main

import (
	"fmt"
	"io"
	"os"
	"text/template"
)

// tag::pipeline[]
func render(w io.Writer, value string) error {
	funcs := template.FuncMap{
		"join": func(a, b string) string {
			return a + ":" + b
		},
	}
	t, err := template.New("pair").Funcs(funcs).
		Parse("{{. | join \"left\"}}\n")
	if err != nil {
		return err
	}
	return t.Execute(w, value)
}

// end::pipeline[]

func main() {
	if err := render(os.Stdout, "right"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
