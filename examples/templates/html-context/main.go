package main

import (
	"errors"
	"fmt"
	"html/template"
	"io"
	"os"
)

func render(w io.Writer, source string, value any) error {
	t, err := template.New("page").Parse(source)
	if err != nil {
		return err
	}
	return t.Execute(w, value)
}

func run(w io.Writer) error {
	// tag::context[]
	const source = `<p>{{.}}</p>
<input value="{{.}}">
<a href="/search?q={{.}}">Search</a>
`
	if err := render(w, source, "A&B"); err != nil {
		return err
	}
	// end::context[]

	// tag::filter[]
	const link = `<a href="{{.}}">Home</a>` + "\n"
	for _, address := range []string{
		"https://example.com/?a=1&b=2", "/home", "javascript:go()",
	} {
		if err := render(w, link, address); err != nil {
			return err
		}
	}
	// end::filter[]

	// tag::script[]
	const script = `<script>const oak = {{.}};</script>` + "\n"
	type tree struct {
		Name   string
		Height int
	}
	if err := render(w, script, tree{"</script>", 12}); err != nil {
		return err
	}
	// end::script[]

	// tag::branch[]
	t, err := template.New("page").Parse(
		`{{if .}}<a title="{{end}}`)
	if err != nil {
		return err
	}
	err = t.Execute(w, true)
	if detail, ok := errors.AsType[*template.Error](err); ok {
		fmt.Fprintln(w, "ErrBranchEnd:",
			detail.ErrorCode == template.ErrBranchEnd)
	}
	_, err = t.Parse(`<p>replacement</p>`)
	fmt.Fprintln(w, err)
	// end::branch[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
