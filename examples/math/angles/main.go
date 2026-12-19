package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

func run(out io.Writer) error {
	// tag::angle-quadrants[]
	for _, v := range [][2]float64{{1, 1}, {-1, 1},
		{-1, -1}, {1, -1}} {
		x, y := v[0], v[1]
		a := math.Atan2(y, x)
		if _, err := fmt.Fprintf(out,
			"(%g,%g): angle/pi=%.2f\n", x, y, a/math.Pi); err != nil {
			return err
		}
	}
	// end::angle-quadrants[]

	// tag::angle-branch[]
	negativeZero := math.Copysign(0, -1)
	a := math.Atan2(0, -1)
	b := math.Atan2(negativeZero, -1)
	if _, err := fmt.Fprintf(out, "axis: %.0f*pi, %.0f*pi\n",
		a/math.Pi, b/math.Pi); err != nil {
		return err
	}
	// end::angle-branch[]

	// tag::hyperbolic-inverse[]
	x := 0.75
	y := math.Tanh(x)
	back := math.Atanh(y)
	_, err := fmt.Fprintf(out, "inverse recovers input: %t\n",
		math.Abs(back-x) < 1e-14)
	// end::hyperbolic-inverse[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
