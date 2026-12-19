package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"text/template"
)

var errNoPrice = errors.New("no price")

func run(w io.Writer) error {
	// tag::missing-key[]
	data := map[string]string{"name": "oak"}
	for _, option := range []string{"default", "zero", "error"} {
		t, err := template.New("row").Option("missingkey=" + option).
			Parse("{{.name}} {{.size}}|")
		if err != nil {
			return err
		}
		err = t.Execute(w, data)
		fmt.Fprintf(w, " %s: %v\n", option, err)
	}
	// end::missing-key[]

	// tag::function-error[]
	t, err := template.New("price").Funcs(template.FuncMap{
		"price": func(name string) (int, error) {
			return 0, errNoPrice
		},
	}).Parse("{{.name}} costs {{price .name}} today")
	if err != nil {
		return err
	}
	err = t.Execute(w, data)
	fmt.Fprintln(w, "|", err)
	if detail, ok := errors.AsType[template.ExecError](err); ok {
		fmt.Fprintln(w, detail.Name, errors.Is(err, errNoPrice))
	}
	// end::function-error[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
