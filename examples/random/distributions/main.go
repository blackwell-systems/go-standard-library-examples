package main

import (
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
)

func run(out io.Writer) error {
	// tag::distribution-transform[]
	r := rand.New(rand.NewPCG(7, 11))
	for range 3 {
		measure := 100 + 15*r.NormFloat64()
		wait := r.ExpFloat64() / 2
		if math.IsNaN(measure) || math.IsInf(measure, 0) ||
			math.IsNaN(wait) || math.IsInf(wait, 0) || wait < 0 {
			return fmt.Errorf("unusable simulated value")
		}
		if _, err := fmt.Fprintf(out, "measure %.1f, wait %.3f s\n",
			measure, wait); err != nil {
			return err
		}
	}
	// end::distribution-transform[]
	// tag::zipf-support[]
	z := rand.NewZipf(r, 2, 1, 3)
	if z == nil {
		return fmt.Errorf("invalid Zipf parameters")
	}
	var counts [4]int
	for range 2050 {
		k := z.Uint64()
		if k >= uint64(len(counts)) {
			return fmt.Errorf("rank %d outside support", k)
		}
		counts[k]++
	}
	if _, err := fmt.Fprintln(out, "drawn:   ", counts); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, "expected:",
		[4]int{1440, 360, 160, 90}); err != nil {
		return err
	}
	// end::zipf-support[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
