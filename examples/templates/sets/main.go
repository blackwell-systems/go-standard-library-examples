package main

import (
	"fmt"
	"io"
	"os"
	"testing/fstest"
	"text/template"
)

// tag::variants[]
func variants() (*template.Template, *template.Template, error) {
	base, err := template.New("page").Parse(
		`{{block "heading" .}}base:{{.}}{{end}}` + "\n")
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

func run(w io.Writer) error {
	base, other, err := variants()
	if err != nil {
		return err
	}
	for _, t := range []*template.Template{base, other} {
		if err := t.Execute(w, "oak"); err != nil {
			return err
		}
	}

	// tag::files[]
	files := fstest.MapFS{
		"default/page.txt": {Data: []byte("default page\n")},
		"custom/page.txt":  {Data: []byte("custom page\n")},
	}
	t, err := template.New("site").ParseFS(files,
		"default/*.txt", "custom/*.txt")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "defined"+t.DefinedTemplates())
	fmt.Fprintln(w, t.Execute(w, nil))
	if err := t.ExecuteTemplate(w, "page.txt", nil); err != nil {
		return err
	}
	// end::files[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
