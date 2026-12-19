package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::trim[]
	for _, s := range []string{"id:42", "id:did", "did"} {
		rest, found := strings.CutPrefix(s, "id:")
		fmt.Fprintf(w, "%q: TrimLeft %q TrimPrefix %q CutPrefix %q %t\n",
			s, strings.TrimLeft(s, "id:"),
			strings.TrimPrefix(s, "id:"), rest, found)
	}
	// end::trim[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
