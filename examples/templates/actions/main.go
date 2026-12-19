package main

import (
	"fmt"
	"io"
	"os"
	"text/template"
	"time"
)

// tag::render[]
type report struct {
	Title string
	Names []string
}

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

func run(w io.Writer) error {
	team := report{Title: "team", Names: []string{"Ada", "Lin"}}
	if err := render(w, team); err != nil {
		return err
	}
	// tag::control[]
	data := struct {
		Title, Owner string
		Steps        []string
		Finished     time.Time
	}{Title: "backup", Steps: []string{"copy", "verify"}}
	for _, source := range []string{
		`{{range $i, $s := .Steps}}{{if $i}}, {{end}}{{$s}}{{end}}`,
		`{{with .Owner}}{{.}}{{else}}{{.Title}} has no owner{{end}}`,
		`{{if .Finished}}true{{end}} {{.Finished.IsZero}}`,
		`{{if "false"}}a nonempty string is true{{end}}`,
		`{{23 -}}  <  {{- 45}} {{-3}}`,
	} {
		t, err := template.New("control").Parse(source + "\n")
		if err != nil {
			return err
		}
		if err := t.Execute(w, data); err != nil {
			return err
		}
	}
	// end::control[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
