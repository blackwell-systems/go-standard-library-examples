package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// tag::retain-record[]
func retainRecord(r *csv.Reader) ([]string, error) {
	row, err := r.Read()
	if err != nil {
		return nil, err
	}
	return slices.Clone(row), nil
}

// end::retain-record[]

func run(w io.Writer) error {
	source := strings.NewReader("a,1\nb,2\n")
	r := csv.NewReader(source)
	r.ReuseRecord = true
	first, err := r.Read()
	if err != nil {
		return err
	}
	saved := slices.Clone(first)
	physical := source.Size() - int64(source.Len())
	logical := r.InputOffset()
	second, err := r.Read()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w,
		"physical=%d logical=%d\nfirst=%q saved=%q next=%q\n",
		physical, logical, first, saved, second)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
