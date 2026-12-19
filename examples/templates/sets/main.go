package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"text/template"
)

// tag::variants[]
func variants() (*template.Template, *template.Template, error) {
	base, err := template.New("page").Parse(
		`{{block "heading" .}}base:{{.}}{{end}}`)
	if err != nil {
		return nil, nil, err
	}
	other, err := base.Clone()
	if err != nil {
		return nil, nil, err
	}
	_, err = other.Parse(`{{define "heading"}}variant:{{.}}{{end}}`)
	if err != nil {
		return nil, nil, err
	}
	return base, other, nil
}

// end::variants[]

func run(out io.Writer) error {
	base, other, err := variants()
	if err != nil {
		return err
	}
	for _, p := range []*template.Template{base, other} {
		var b bytes.Buffer
		if err := p.Execute(&b, "oak"); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(out, b.String()); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
