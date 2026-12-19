package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::record-result[]
func readEach(w io.Writer, input string, fields int) {
	r := csv.NewReader(strings.NewReader(input))
	r.FieldsPerRecord = fields
	for {
		row, err := r.Read()
		var pe *csv.ParseError
		if errors.As(err, &pe) {
			fmt.Fprintf(w, "%q from line %d, at %d:%d: %v\n",
				row, pe.StartLine, pe.Line, pe.Column, pe.Err)
			continue
		}
		fmt.Fprintf(w, "%q %v\n", row, err)
		if err != nil {
			return
		}
	}
}

// end::record-result[]

func run(w io.Writer) error {
	// tag::record-inputs[]
	readEach(w, "a,b\nc,d,e\n", 3)
	readEach(w, "a,\"bad\"x\nc,d\n", 2)
	readEach(w, "7,\"says \"no\"\n8,paid\n\"\n9,open\n", 2)
	// end::record-inputs[]
	fmt.Fprintln(w)
	// tag::positions[]
	r := csv.NewReader(strings.NewReader("é,\"x\ny\",z\r\n"))
	row, err := r.Read()
	if err != nil {
		return err
	}
	for i, field := range row {
		line, col := r.FieldPos(i)
		fmt.Fprintf(w, "%q at %d:%d\n", field, line, col)
	}
	fmt.Fprintf(w, "offset %d\n", r.InputOffset())
	// end::positions[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
