package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

// tag::lifecycle[]
func report(out io.Writer, rows []string) error {
	tw := tabwriter.NewWriter(out, 0, 4, 1, ' ', 0)
	for _, row := range rows {
		if _, err := io.WriteString(tw, row); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}
	if err := tw.Flush(); err != nil {
		return fmt.Errorf("flush report: %w", err)
	}
	return nil
}

// end::lifecycle[]

func run(w io.Writer) error {
	var b bytes.Buffer
	tw := tabwriter.NewWriter(&b, 0, 4, 1, ' ', 0)
	if _, err := io.WriteString(tw, "a\tX\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "before flush: %q\n", b.String()); err != nil {
		return err
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "after flush: %q\n", b.String()); err != nil {
		return err
	}
	return report(w, []string{"id\tstate\n", "job-12\tready\n"})
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
