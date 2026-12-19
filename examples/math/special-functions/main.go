package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

func run(out io.Writer) error {
	// tag::complement-tail[]
	x := 6.0
	complement := 1 - math.Erf(x)
	tail := math.Erfc(x)
	if _, err := fmt.Fprintf(out,
		"subtraction zero=%t direct tail positive=%t\n",
		complement == 0, tail > 0); err != nil {
		return err
	}
	// end::complement-tail[]

	// tag::gamma-log-magnitude[]
	g := math.Gamma(172)
	l, sign := math.Lgamma(172)
	if _, err := fmt.Fprintf(out,
		"gamma overflow=%t log magnitude finite=%t sign=%d\n",
		math.IsInf(g, 1), !math.IsInf(l, 0) && !math.IsNaN(l),
		sign); err != nil {
		return err
	}
	// end::gamma-log-magnitude[]

	// tag::gamma-sign[]
	l, sign = math.Lgamma(-0.5)
	g = math.Gamma(-0.5)
	_, err := fmt.Fprintf(out, "negative gamma: sign=%d match=%t\n",
		sign, math.Abs(float64(sign)*math.Exp(l)-g) < 1e-14)
	// end::gamma-sign[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
