package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

func run(w io.Writer) error {
	// tag::retain-record[]
	source := strings.NewReader("a,1\nb,2\n")
	r := csv.NewReader(source)
	r.ReuseRecord = true
	first, err := r.Read()
	if err != nil {
		return err
	}
	saved := slices.Clone(first)
	fmt.Fprintf(w, "offset=%d unread=%d\n",
		r.InputOffset(), source.Len())
	second, err := r.Read()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "first=%q saved=%q second=%q\n",
		first, saved, second)
	// end::retain-record[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
