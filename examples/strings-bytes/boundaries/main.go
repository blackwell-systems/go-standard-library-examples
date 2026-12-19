package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::last-cut[]
	for _, s := range []string{"a=b=c", "name=", "name"} {
		before, after, found := strings.Cut(s, "=")
		fmt.Fprintf(w, "%q first: %q %q %t\n", s, before, after, found)
		before, after, found = strings.CutLast(s, "=")
		fmt.Fprintf(w, "%q last:  %q %q %t\n", s, before, after, found)
	}
	// end::last-cut[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
