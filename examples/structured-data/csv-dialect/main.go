package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

const input = "id;note\r\n# ignored\r\n7;\"north;\r\n\"\"gate\"\"\"\r\n"

// tag::dialect[]
func readTable(r io.Reader) ([][]string, error) {
	cr := csv.NewReader(r)
	cr.Comma = ';'
	cr.Comment = '#'
	cr.FieldsPerRecord = 2
	return cr.ReadAll()
}

// end::dialect[]

func run(w io.Writer) error {
	rows, err := readTable(strings.NewReader(input))
	if err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(w, "%q %q\n", row[0], row[1]); err != nil {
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
