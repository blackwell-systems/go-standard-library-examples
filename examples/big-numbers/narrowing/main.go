package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	w := bufio.NewWriter(out)
	// tag::narrowing-midpoint[]
	least := big.NewFloat(math.SmallestNonzeroFloat64)
	for _, scale := range []float64{0.5, 0.75, 1.25} {
		x := new(big.Float).Mul(least, big.NewFloat(scale))
		f, acc := x.Float64()
		fmt.Fprintf(w, "%v: bits=%016x %s\n",
			scale, math.Float64bits(f), acc)
	}
	// end::narrowing-midpoint[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
