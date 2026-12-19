package main

import (
	"fmt"
	"html"
	"io"
	"os"
	"text/template"
)

func run(w io.Writer) error {
	// tag::explicit[]
	text := html.EscapeString("A&B")
	if _, err := io.WriteString(w, text+"\n"); err != nil {
		return err
	}
	fmt.Fprintln(w, template.URLQueryEscaper("A&B C"))

	fmt.Fprintln(w, html.UnescapeString("&#65;&amp;&lt;"))
	fmt.Fprintln(w, template.HTMLEscaper("a", "b"),
		template.HTMLEscaper(1, 2), template.HTMLEscaper(nil))
	// end::explicit[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
