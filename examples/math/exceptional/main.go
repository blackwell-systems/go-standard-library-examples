package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

func run(out io.Writer) error {
	// tag::exceptional-order[]
	nan := math.NaN()
	inf := math.Inf(1)
	if _, err := fmt.Fprintf(out, "NaN outside 0 to 100: %t\n",
		nan < 0 || nan > 100); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "math.Max=%g max=%g\n",
		math.Max(nan, inf), max(nan, inf)); err != nil {
		return err
	}
	neg := math.Copysign(0, -1)
	_, err := fmt.Fprintf(out, "%g: equal=%t signbit=%t abs=%g\n",
		neg, neg == 0, math.Signbit(neg), math.Abs(neg))
	// end::exceptional-order[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
