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

// tag::shortest[]
func shortest(v float32) string {
	return strconv.FormatFloat(float64(v), 'g', -1, 32)
}

// end::shortest[]

// tag::complex[]
func complexText(text string) (string, error) {
	v, err := strconv.ParseComplex(text, 64)
	if err != nil {
		return "", err
	}
	return strconv.FormatComplex(v, 'g', -1, 64), nil
}

// end::complex[]

func run(w io.Writer) error {
	a, b, err := rounded("16777217")
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(w, "32 bits: %.0f; 64 bits: %.0f\n", a, b); err != nil {
		return err
	}
	v := float32(0.1)
	if _, err = fmt.Fprintf(w, "shortest: %s; widened: %s\n", shortest(v), strconv.FormatFloat(float64(v), 'g', -1, 64)); err != nil {
		return err
	}
	c, err := complexText("1.25-2.5i")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, "complex:", c)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
