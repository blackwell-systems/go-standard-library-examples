package main

import (
	"fmt"
	"io"
	"iter"
	"os"
	"text/template"
)

// tag::pairs[]
func pairs() iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		for i, name := range []string{"oak", "elm"} {
			if !yield(name, i+10) {
				return
			}
		}
	}
}

// end::pairs[]

// tag::range[]
func render(w io.Writer, source string, data any) error {
	t, err := template.New("range").Parse(source)
	if err != nil {
		return err
	}
	return t.Execute(w, data)
}

// end::range[]

func run(w io.Writer) error {
	if err := render(w, "{{range 3}}[{{.}}]{{end}}\n", nil); err != nil {
		return err
	}
	return render(w, "{{range $k, $v := .}}{{$k}}={{$v}};{{end}}\n", pairs())
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
