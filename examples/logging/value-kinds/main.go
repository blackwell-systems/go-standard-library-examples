package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

// tag::kind-access[]
func describe(w io.Writer, v slog.Value) {
	switch v.Kind() {
	case slog.KindInt64:
		fmt.Fprintf(w, "%s: %d (%T)\n", v.Kind(), v.Int64(), v.Any())
	case slog.KindString:
		fmt.Fprintf(w, "%s: %q\n", v.Kind(), v.String())
	default:
		fmt.Fprintf(w, "%s: formatted as %q\n", v.Kind(), v.String())
	}
}

// end::kind-access[]

// tag::kind-values[]
type port int

func values(w io.Writer) {
	describe(w, slog.AnyValue(int16(7)))
	describe(w, slog.AnyValue("7"))
	describe(w, slog.AnyValue(port(7)))
	describe(w, slog.BoolValue(true))
}

// end::kind-values[]

func run(w io.Writer) error {
	values(w)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
