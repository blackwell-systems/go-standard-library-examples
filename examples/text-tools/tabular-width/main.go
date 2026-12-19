package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

// tag::width[]
func rendered(input string, flags uint) (string, error) {
	var b bytes.Buffer
	tw := tabwriter.NewWriter(&b, 0, 4, 1, ' ', flags)
	if _, err := io.WriteString(tw, input); err != nil {
		return "", err
	}
	if err := tw.Flush(); err != nil {
		return "", err
	}
	return b.String(), nil
}

// end::width[]

func run(w io.Writer) error {
	for _, tc := range []struct {
		label string
		input string
		flags uint
	}{
		{"runes", "界\tX\ne\u0301\tY\n", 0},
		{"escaped", "\xffa\tb\xff\tX\nlong\tY\n", tabwriter.StripEscape},
		{"markup", "<b>x</b>&amp;\tX\nabc\tY\n", tabwriter.FilterHTML},
	} {
		out, err := rendered(tc.input, tc.flags)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s: %q\n", tc.label, out); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
