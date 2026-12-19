package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

// tag::alignment[]
func aligned(input string, minwidth int,
	pad byte, flags uint) (string, error) {
	var b bytes.Buffer
	var tw tabwriter.Writer
	tw.Init(&b, minwidth, 4, 1, pad, flags)
	if _, err := io.WriteString(&tw, input); err != nil {
		return "", err
	}
	if err := tw.Flush(); err != nil {
		return "", err
	}
	return b.String(), nil
}

// end::alignment[]

func run(w io.Writer) error {
	input := "a\tX\nlong\tY\n"
	right, err := aligned(input, 6, '.', tabwriter.AlignRight|tabwriter.Debug)
	if err != nil {
		return err
	}
	tabs, err := aligned(input, 0, '\t', tabwriter.AlignRight|tabwriter.Debug)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "right: %q\ntabs: %q\n", right, tabs)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
