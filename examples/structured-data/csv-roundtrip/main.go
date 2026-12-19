package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::roundtrip[]
	for _, row := range [][]string{
		{"a;b", "x\ny", `a"b`},
		{"#8", "hash"},
		{""},
		{"c\r\nd"},
	} {
		var b bytes.Buffer
		cw := csv.NewWriter(&b)
		cw.Comma = ';'
		if err := cw.WriteAll([][]string{row}); err != nil {
			return err
		}
		fmt.Fprintf(w, "%q writes %q\n", row, b.String())
		cr := csv.NewReader(&b)
		cr.Comma = ';'
		cr.Comment = '#'
		back, err := cr.Read()
		fmt.Fprintf(w, "  reads %q %v\n", back, err)
	}
	// end::roundtrip[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
