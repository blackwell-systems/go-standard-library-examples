package main

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	w := bufio.NewWriter(out)
	// tag::decimal-termination[]
	for _, r := range []*big.Rat{big.NewRat(1, 8), big.NewRat(1, 6)} {
		digits, exact := r.FloatPrec()
		fmt.Fprintf(w, "%s: digits=%d exact=%t text=%s\n",
			r, digits, exact, r.FloatString(digits))
	}
	// end::decimal-termination[]
	// tag::decimal-rounding[]
	fmt.Fprintln(w, big.NewRat(1, 8).FloatString(2),
		big.NewRat(-1, 8).FloatString(2),
		big.NewRat(-1, 1000).FloatString(2))
	fmt.Fprintln(w, big.NewFloat(0.125).Text('f', 2))
	// end::decimal-rounding[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
