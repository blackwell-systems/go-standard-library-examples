package main

import (
	"errors"
	"fmt"
	"go/build/constraint"
	"io"
	"os"
	"slices"
)

// tag::constraints[]
func describe(w io.Writer, line string) {
	fmt.Fprintln(w, line)
	x, err := constraint.Parse(line)
	if bad, ok := errors.AsType[*constraint.SyntaxError](err); ok {
		fmt.Fprintf(w, "  offset %d: %s\n", bad.Offset, bad.Err)
		return
	}
	if err != nil {
		fmt.Fprintln(w, " ", err)
		return
	}
	fmt.Fprintln(w, "  expression:", x)
	for _, tags := range [][]string{{"linux"}, {"linux", "special"}} {
		ok := x.Eval(func(tag string) bool {
			return slices.Contains(tags, tag)
		})
		fmt.Fprintf(w, "  with %v: %t\n", tags, ok)
	}
	fmt.Fprintf(w, "  minimum: %q\n", constraint.GoVersion(x))
}

// end::constraints[]

func run(w io.Writer) error {
	describe(w, "//go:build linux && special")
	describe(w, "// +build linux,special darwin")
	describe(w, "//go:build (linux && !linux && go1.20) || go1.21")
	describe(w, "//go:build linux &&")
	describe(w, "// an ordinary comment")
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
