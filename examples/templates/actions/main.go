package main

import (
	"fmt"
	"io"
	"os"
	"text/template"
)

type report struct {
	Title string
	Names []string
}

// tag::render[]
func render(w io.Writer, data report) error {
	const source = `{{.Title}}:{{range .Names}}` +
		` [{{.}}/{{$.Title}}]{{else}} empty{{end}}` + "\n"
	t, err := template.New("report").Parse(source)
	if err != nil {
		return err
	}
	return t.Execute(w, data)
}

// end::render[]

func main() {
	if err := render(os.Stdout, report{"team", []string{"Ada", "Lin"}}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
