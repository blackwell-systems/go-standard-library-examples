package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

func run(out io.Writer) error {
	// tag::float-neighbors[]
	x := 1.0
	below := math.Nextafter(x, 0)
	above := math.Nextafter(x, 2)
	for _, v := range []float64{below, x, above} {
		word := math.Float64bits(v)
		if _, err := fmt.Fprintf(out, "%016x\n", word); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(out, "gaps: %t %t\n",
		x-below == 0x1p-53, above-x == 0x1p-52); err != nil {
		return err
	}
	// end::float-neighbors[]

	// tag::float-exponent[]
	fraction, exponent := math.Frexp(12)
	restored := math.Ldexp(fraction, exponent)
	_, err := fmt.Fprintf(out, "fraction=%g exponent=%d ",
		fraction, exponent)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "restored=%g\n", restored)
	// end::float-exponent[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
