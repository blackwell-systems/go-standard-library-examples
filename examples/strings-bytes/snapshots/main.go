package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::snapshot[]
	var b strings.Builder
	b.WriteString("one")
	first := b.String()
	b.WriteString(":two")
	second := b.String()
	b.Reset()
	b.WriteString("new")
	fmt.Fprintf(w, "%q %q %q\n", first, second, b.String())
	// end::snapshot[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
