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

func render(w io.Writer, source string, data any) error {
	t, err := template.New("range").Parse(source)
	if err != nil {
		return err
	}
	return t.Execute(w, data)
}

func run(w io.Writer) error {
	// tag::range[]
	const (
		none = `{{range .}}[{{.}}]{{end}}`
		one  = `{{range $v := .}}[{{$v}} dot={{.}}]{{end}}`
		two  = `{{range $k, $v := .}}[{{$k}} {{$v}} dot={{.}}]{{end}}`
	)
	heights := map[string]int{"oak": 10, "elm": 11}
	for _, c := range []struct {
		source string
		data   any
	}{
		{none, 3},
		{one, heights},
		{two, heights},
		{one, pairs()},
		{two, pairs()},
	} {
		if err := render(w, c.source+"\n", c.data); err != nil {
			return err
		}
	}
	// end::range[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
