package main

import (
	"fmt"
	"io"
	"os"
	"unicode"
)

func run(w io.Writer) error {
	// tag::category[]
	for _, name := range []string{"Uppercase_Letter", "Nd", "Capital"} {
		key := name
		if canonical, ok := unicode.CategoryAliases[name]; ok {
			key = canonical
		}
		table, ok := unicode.Categories[key]
		if !ok {
			fmt.Fprintf(w, "%s: unknown category\n", name)
			continue
		}
		fmt.Fprintf(w, "%s: A=%t 7=%t\n", name,
			unicode.Is(table, 'A'), unicode.Is(table, '7'))
	}
	// end::category[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
