package main

import (
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

func run(w io.Writer) error {
	// tag::format-table[]
	tw := tabwriter.NewWriter(w, 0, 4, 1, ' ', 0)
	_, err := io.WriteString(tw, "a\tx\tend\n"+
		"long\tyy\tz\n"+
		"plain\n"+
		"b\tq\n")
	if err != nil {
		return err
	}
	return tw.Flush()
	// end::format-table[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
