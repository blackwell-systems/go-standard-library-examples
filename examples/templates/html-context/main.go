package main

import (
	"fmt"
	"html/template"
	"io"
	"os"
)

// tag::context[]
func render(w io.Writer, value string) error {
	const source = `<p>{{.}}</p><input value="{{.}}">` +
		`<a href="/search?q={{.}}">Search</a>` + "\n"
	t, err := template.New("page").Parse(source)
	if err != nil {
		return err
	}
	return t.Execute(w, value)
}

// end::context[]

func main() {
	if err := render(os.Stdout, "A&B"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
