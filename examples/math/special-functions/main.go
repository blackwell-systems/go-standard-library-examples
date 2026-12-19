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
		"1-Erf(6)=%g Erfc(6)=%.3e\n", complement, tail); err != nil {
		return err
	}
	// end::complement-tail[]

	// tag::gamma-log-magnitude[]
	g := math.Gamma(172)
	l, sign := math.Lgamma(172)
	if _, err := fmt.Fprintf(out,
		"Gamma(172)=%g Lgamma(172)=%.3f sign=%d\n",
		g, l, sign); err != nil {
		return err
	}
	// end::gamma-log-magnitude[]

	// tag::gamma-sign[]
	l, sign = math.Lgamma(-0.5)
	g = math.Gamma(-0.5)
	_, err := fmt.Fprintf(out,
		"Gamma(-0.5)=%.4f sign=%d from logarithm=%.4f\n",
		g, sign, float64(sign)*math.Exp(l))
	// end::gamma-sign[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
