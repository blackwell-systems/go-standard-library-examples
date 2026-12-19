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
func readRecord(r *csv.Reader, w io.Writer) error {
	row, err := r.Read()
	if err == nil {
		_, err = fmt.Fprintf(w, "record=%q\n", row)
		return err
	}
	var pe *csv.ParseError
	if !errors.As(err, &pe) {
		return err
	}
	_, writeErr := fmt.Fprintf(w, "fields=%q count=%t quote=%t\n",
		row, errors.Is(err, csv.ErrFieldCount),
		errors.Is(err, csv.ErrQuote))
	return writeErr
}

// end::record-result[]

func run(w io.Writer) error {
	r := csv.NewReader(strings.NewReader("é,\"x\ny\",z\r\n"))
	row, err := r.Read()
	if err != nil {
		return err
	}
	line, col := r.FieldPos(1)
	lastLine, lastCol := r.FieldPos(2)
	if _, err := fmt.Fprintf(w,
		"row=%q\nsecond=%d:%d third=%d:%d offset=%d\n",
		row, line, col, lastLine, lastCol, r.InputOffset()); err != nil {
		return err
	}
	r = csv.NewReader(strings.NewReader("a,b\n"))
	r.FieldsPerRecord = 3
	if err := readRecord(r, w); err != nil {
		return err
	}
	r = csv.NewReader(strings.NewReader("a,\"bad\"x\n"))
	return readRecord(r, w)
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
