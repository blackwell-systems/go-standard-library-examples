package main

import (
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

// tag::format-table[]
func format(w io.Writer, input string, flags uint) error {
	tw := tabwriter.NewWriter(w, 0, 4, 1, ' ', flags)
	if _, err := io.WriteString(tw, input); err != nil {
		return err
	}
	return tw.Flush()
}

// end::format-table[]
func run(w io.Writer) error {
	return format(w, "a\tx\tend\nlong\tyy\tz\nplain\nb\tq\n", 0)
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
