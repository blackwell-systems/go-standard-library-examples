package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::repair[]
	const s = "a\xff\xfeb\uFFFD"
	fmt.Fprintf(w, "input:   %+q\n", s)
	fmt.Fprintf(w, "upper:   %+q\n", strings.ToUpper(s))
	fmt.Fprintf(w, "repair:  %+q\n", strings.ToValidUTF8(s, "?"))
	fmt.Fprintf(w, "removed: %+q\n", strings.ToValidUTF8(s, ""))
	// end::repair[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
