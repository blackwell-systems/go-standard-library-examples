package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::rounding[]
func rounded(text string) (float64, float64, error) {
	a, err := strconv.ParseFloat(text, 32)
	if err != nil {
		return 0, 0, err
	}
	b, err := strconv.ParseFloat(text, 64)
	return a, b, err
}

// end::rounding[]

func run(w io.Writer) error {
	a, b, err := rounded("16777217")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "32 bits: %.0f\n64 bits: %.0f\n", a, b)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
