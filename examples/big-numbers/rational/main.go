package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	// tag::exact-fraction[]
	a, b := big.NewRat(1, 3), big.NewRat(1, 6)
	sum := new(big.Rat).Add(a, b)
	if _, err := fmt.Fprintf(out, "sum=%s\n",
		sum.RatString()); err != nil {
		return err
	}
	// end::exact-fraction[]
	// tag::decimal-source[]
	decimal := big.NewRat(1, 10)
	binary := new(big.Rat).SetFloat64(0.1)
	if _, err := fmt.Fprintf(out, "decimal=%s float-derived=%s\n",
		decimal.RatString(), binary.RatString()); err != nil {
		return err
	}
	// end::decimal-source[]
	// tag::decimal-termination[]
	for _, r := range []*big.Rat{big.NewRat(1, 8), big.NewRat(1, 6)} {
		digits, exact := r.FloatPrec()
		if _, err := fmt.Fprintf(out, "%s: digits=%d finite=%t\n",
			r.RatString(), digits, exact); err != nil {
			return err
		}
	}
	// end::decimal-termination[]
	// tag::decimal-rounding[]
	_, err := fmt.Fprintf(out, "decimal ties: %s %s\n",
		big.NewRat(1, 8).FloatString(2),
		big.NewRat(-1, 8).FloatString(2))
	// end::decimal-rounding[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
