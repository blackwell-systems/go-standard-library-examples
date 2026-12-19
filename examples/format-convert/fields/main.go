package main

import (
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::fields[]
	for _, c := range []struct {
		format string
		value  any
	}{
		{"%6d", 42}, {"%-6d", 42}, {"%06d", -42}, {"%-06d", 42},
		{"%+d", 42}, {"% d", 42}, {"%#x", 255},
		{"%8.2f", 12.345}, {"%.3g", 12.345}, {"%.3g", 12345.0},
		{"%6s", "café"}, {"%6.2s", "café"}, {"%.4x", "café"},
		{"%.1f", 1.5 + 2i},
	} {
		fmt.Fprintf(w, "%-6s |"+c.format+"|\n", c.format, c.value)
	}
	// end::fields[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
