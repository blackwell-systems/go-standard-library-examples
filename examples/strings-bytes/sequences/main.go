package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// tag::first-line[]
func firstLine(s string) string {
	for line := range strings.Lines(s) {
		return line
	}
	return ""
}

// end::first-line[]

func run(w io.Writer) error {
	// tag::count[]
	seq := strings.SplitSeq("a b c", " ")
	fmt.Fprintf(w, "first pass: %q\n", slices.Collect(seq))
	fmt.Fprintf(w, "same value: %q\n", slices.Collect(seq))
	seq = strings.SplitSeq("a b c", " ")
	fmt.Fprintf(w, "new value:  %q\n", slices.Collect(seq))
	fmt.Fprintf(w, "first line: %q\n", firstLine("one\ntwo"))
	// end::count[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
