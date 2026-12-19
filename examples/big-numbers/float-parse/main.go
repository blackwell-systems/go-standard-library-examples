package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
)

// tag::parse-finite[]
func parseFinite(s string) (*big.Float, error) {
	f, _, err := big.ParseFloat(s, 10, 64, big.ToNearestEven)
	if err != nil {
		return nil, err
	}
	if f.IsInf() {
		return nil, errors.New("number is not finite")
	}
	return f, nil
}

// end::parse-finite[]

func run(out io.Writer) error {
	w := bufio.NewWriter(out)
	// tag::parse-cases[]
	for _, s := range []string{
		"1.25", "1.25 ", "1.25kg", "kg", "1e1000000000",
	} {
		raw, _, err := big.ParseFloat(s, 10, 64, big.ToNearestEven)
		fmt.Fprintf(w, "%q: %v, %v\n", s, raw, err)
		if _, err := parseFinite(s); err != nil {
			fmt.Fprintln(w, "  rejected")
		}
	}
	// end::parse-cases[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
