package main

import (
	"fmt"
	"go/ast"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::directives[]
	for _, line := range []string{
		`//go:generate tool "two words"`,
		`//go:generate tool "two`,
		`// go:generate tool`,
	} {
		d, ok := ast.ParseDirective(0, line)
		if !ok {
			fmt.Fprintf(w, "%s\n  not a directive\n", line)
			continue
		}
		fmt.Fprintf(w, "%s\n  tool %q name %q\n", line, d.Tool, d.Name)
		args, err := d.ParseArgs()
		if err != nil {
			fmt.Fprintln(w, "  error:", err)
		}
		for _, arg := range args {
			fmt.Fprintf(w, "  argument %q at %d\n", arg.Arg, arg.Pos)
		}
	}
	// end::directives[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
