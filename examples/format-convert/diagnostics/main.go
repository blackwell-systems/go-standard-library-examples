package main

import (
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::diagnostic[]
	for _, call := range []struct {
		format string
		values []any
	}{
		{"%d", []any{"oak"}},
		{"%d %s", []any{1}},
		{"%d", []any{1, 2}},
		{"%[1]d", []any{1, 2}},
		{"%[3]d", []any{1, 2}},
		{"%*d", []any{"6", 1}},
		{"%d%", []any{50}},
	} {
		text := fmt.Sprintf(call.format, call.values...)
		fmt.Fprintf(w, "%-5s %s\n", call.format, text)
	}
	// end::diagnostic[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
