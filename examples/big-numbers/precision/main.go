package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	// tag::rounding-midpoint[]
	x := big.NewRat(9, 8)
	for _, mode := range []big.RoundingMode{
		big.ToNearestEven, big.ToNearestAway, big.ToZero,
		big.AwayFromZero, big.ToNegativeInf, big.ToPositiveInf,
	} {
		f := new(big.Float).SetPrec(3).SetMode(mode).SetRat(x)
		if _, err := fmt.Fprintf(out, "%s: %s %s\n",
			mode, f.Text('f', 2), f.Acc()); err != nil {
			return err
		}
	}
	// end::rounding-midpoint[]
	// tag::double-rounding[]
	x.SetFrac64(37, 32)
	direct := new(big.Float).SetPrec(3).SetRat(x)
	staged := new(big.Float).SetPrec(4).SetRat(x)
	staged.SetPrec(3)
	if _, err := fmt.Fprintf(out, "direct=%s staged=%s\n",
		direct.Text('f', 2), staged.Text('f', 2)); err != nil {
		return err
	}
	// end::double-rounding[]
	// tag::precision-history[]
	f := new(big.Float).SetPrec(4).SetRat(big.NewRat(7, 6))
	before := f.Acc()
	f.SetPrec(12)
	_, err := fmt.Fprintf(out, "value=%s accuracy=%s -> %s\n",
		f.Text('f', 3), before, f.Acc())
	// end::precision-history[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
