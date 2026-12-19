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
	// tag::rounding-midpoint[]
	x, y := big.NewRat(9, 8), big.NewRat(-9, 8)
	for _, mode := range []big.RoundingMode{
		big.ToNearestEven, big.ToNearestAway, big.ToZero,
		big.AwayFromZero, big.ToNegativeInf, big.ToPositiveInf,
	} {
		p := new(big.Float).SetPrec(3).SetMode(mode).SetRat(x)
		n := new(big.Float).SetPrec(3).SetMode(mode).SetRat(y)
		fmt.Fprintf(w, "%-13s  %.2f %s  %.2f %s\n",
			mode, p, p.Acc(), n, n.Acc())
	}
	// end::rounding-midpoint[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
