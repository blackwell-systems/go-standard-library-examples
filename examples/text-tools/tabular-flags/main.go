package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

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

func run(w io.Writer) error {
	// tag::alignment[]
	const debug = tabwriter.Debug
	for _, c := range []struct {
		input    string
		minwidth int
		pad      byte
		flags    uint
	}{
		{"a\tX\nlong\tY\n", 6, '.', tabwriter.AlignRight | debug},
		{"a\tX\nlong\tY\n", 0, '\t', tabwriter.AlignRight | debug},
		{"\tx\tX\n\tlong\tY\n", 4, ' ', tabwriter.TabIndent | debug},
		{"a\v\vX\nb\v\vY\n", 0, ' ', tabwriter.DiscardEmptyColumns | debug},
		{"a\v\tX\nb\v\tY\n", 0, ' ', tabwriter.DiscardEmptyColumns | debug},
	} {
		text, err := aligned(c.input, c.minwidth, c.pad, c.flags)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%q\n", text)
	}
	// end::alignment[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
