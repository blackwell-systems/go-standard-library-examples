package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

func run(out io.Writer) error {
	// tag::stable-small-arguments[]
	x := 0x1p-54
	if _, err := fmt.Fprintf(out,
		"Exp(x)-1=%g Expm1(x)=%.4g\n",
		math.Exp(x)-1, math.Expm1(x)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out,
		"Log(1+x)=%g Log1p(x)=%.4g\n",
		math.Log(1+x), math.Log1p(x)); err != nil {
		return err
	}
	// end::stable-small-arguments[]

	// tag::stable-magnitude[]
	a, b := 1e308, 1e308
	naive := math.Sqrt(a*a + b*b)
	h := math.Hypot(a, b)
	if _, err := fmt.Fprintf(out,
		"square root=%g Hypot=%.4g\n", naive, h); err != nil {
		return err
	}
	// end::stable-magnitude[]

	// tag::fused-rounding[]
	p, q := 1+0x1p-27, 1-0x1p-27
	separate := float64(p*q) - 1
	fused := math.FMA(p, q, -1)
	_, err := fmt.Fprintf(out, "separate=%g fused=%x\n",
		separate, fused)
	// end::fused-rounding[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
