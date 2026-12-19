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
		"exp subtraction lost=%t expm1 nonzero=%t\n",
		math.Exp(x)-1 == 0, math.Expm1(x) > 0); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out,
		"log rounded input lost=%t log1p nonzero=%t\n",
		math.Log(1+x) == 0, math.Log1p(x) > 0); err != nil {
		return err
	}
	// end::stable-small-arguments[]

	// tag::stable-magnitude[]
	a, b := 1e308, 1e308
	naive := math.Sqrt(a*a + b*b)
	h := math.Hypot(a, b)
	if _, err := fmt.Fprintf(out,
		"naive overflow=%t hypot finite=%t\n",
		math.IsInf(naive, 1), !math.IsInf(h, 0)); err != nil {
		return err
	}
	// end::stable-magnitude[]

	// tag::fused-rounding[]
	p, q := 1+0x1p-27, 1-0x1p-27
	separate := float64(p*q) - 1
	fused := math.FMA(p, q, -1)
	_, err := fmt.Fprintf(out, "separate=%g fused exact=%t\n",
		separate, fused == -0x1p-54)
	// end::fused-rounding[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
