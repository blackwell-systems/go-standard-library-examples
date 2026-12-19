package main

import (
	"fmt"
	"html"
	"io"
	"os"
	"text/template"
)

// tag::explicit[]
func writeText(w io.Writer, value string) error {
	_, err := io.WriteString(w, html.EscapeString(value))
	return err
}

func queryValue(value string) string {
	return template.URLQueryEscaper(value)
}

// end::explicit[]

func run(w io.Writer) error {
	if err := writeText(w, "A&B"); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "\nquery=%s\n", queryValue("A&B"))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
