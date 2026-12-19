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
	library := math.IsInf(math.Max(nan, inf), 1)
	builtin := math.IsNaN(max(nan, inf))
	if _, err := fmt.Fprintf(out,
		"library infinity=%t built-in NaN=%t\n",
		library, builtin); err != nil {
		return err
	}
	neg := math.Copysign(0, -1)
	_, err := fmt.Fprintf(out, "zero equal=%t signs=%t,%t\n",
		neg == 0, math.Signbit(neg), math.Signbit(math.Abs(neg)))
	// end::exceptional-order[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
