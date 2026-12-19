package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

func rendered(input string, flags uint) (string, error) {
	var b bytes.Buffer
	tw := tabwriter.NewWriter(&b, 0, 4, 1, '.', flags)
	if _, err := io.WriteString(tw, input); err != nil {
		return "", err
	}
	if err := tw.Flush(); err != nil {
		return "", err
	}
	return b.String(), nil
}

func run(w io.Writer) error {
	// tag::width[]
	for _, c := range []struct {
		input string
		flags uint
	}{
		{"界\tX\ne\u0301\tY\n", 0},
		{"\xffa\tb\xff\tX\nlong\tY\n", tabwriter.StripEscape},
		{"<b>x</b>&amp;\tX\nabc\tY\n", tabwriter.FilterHTML},
		{"R&D\tX\nSales\tY\n", tabwriter.FilterHTML},
	} {
		text, err := rendered(c.input, c.flags)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%+q\n", text)
	}
	// end::width[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
