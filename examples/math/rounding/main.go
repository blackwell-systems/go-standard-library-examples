package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

func run(out io.Writer) error {
	// tag::rounding-policy[]
	for _, x := range []float64{-3.5, -2.5, 2.5, 3.5} {
		if _, err := fmt.Fprintf(out,
			"%g: floor=%g ceil=%g trunc=%g round=%g even=%g\n",
			x, math.Floor(x), math.Ceil(x), math.Trunc(x),
			math.Round(x), math.RoundToEven(x)); err != nil {
			return err
		}
	}
	// end::rounding-policy[]

	// tag::remainder-policy[]
	x, y := float64(1<<53), 3.0
	q := math.RoundToEven(x / y)
	naive := x - float64(q*y)
	_, err := fmt.Fprintf(out, "mod=%g remainder=%g naive=%g\n",
		math.Mod(x, y), math.Remainder(x, y), naive)
	// end::remainder-policy[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
