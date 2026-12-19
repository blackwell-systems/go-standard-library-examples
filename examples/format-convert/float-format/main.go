package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::shortest[]
func shortest(v float32) (string, string) {
	narrow := strconv.FormatFloat(float64(v), 'g', -1, 32)
	widened := strconv.FormatFloat(float64(v), 'g', -1, 64)
	return narrow, widened
}

// end::shortest[]

func run(w io.Writer) error {
	// tag::formats[]
	for _, format := range []byte("fegxb") {
		fmt.Fprintf(w, "%c %-21s %s\n", format,
			strconv.FormatFloat(1234.5, format, -1, 64),
			strconv.FormatFloat(1234.5, format, 2, 64))
	}
	// end::formats[]
	narrow, widened := shortest(0.1)
	_, err := fmt.Fprintf(w, "32 bits: %s\n64 bits: %s\n", narrow, widened)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
