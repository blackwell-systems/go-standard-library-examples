package main

import (
	"fmt"
	"io"
	"os"
)

// tag::directives[]
func directives() string {
	return fmt.Sprintf("%[2]s:%04[1]d %s", 7, "oak")
}

// end::directives[]

// tag::dynamic[]
func dynamic() string {
	return fmt.Sprintf("%[3]*.[2]*[1]f", 12.0, 2, 6)
}

// end::dynamic[]

func run(w io.Writer) error {
	_, err := fmt.Fprintf(w, "%s\n|%s|\n", directives(), dynamic())
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
