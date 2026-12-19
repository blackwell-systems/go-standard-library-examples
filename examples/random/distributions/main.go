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
	normal := 100 + 15*r.NormFloat64()
	wait := r.ExpFloat64() / 2
	if math.IsNaN(normal) || math.IsInf(normal, 0) ||
		math.IsNaN(wait) || math.IsInf(wait, 0) || wait < 0 {
		return fmt.Errorf("unusable simulated value")
	}
	if _, err := fmt.Fprintln(out,
		"finite simulated values admitted"); err != nil {
		return err
	}
	// end::distribution-transform[]
	// tag::zipf-support[]
	r = rand.New(rand.NewPCG(7, 11))
	z := rand.NewZipf(r, 2, 1, 3)
	if z == nil {
		return fmt.Errorf("invalid Zipf parameters")
	}
	for i := 0; i < 3; i++ {
		k := z.Uint64()
		if k > 3 {
			return fmt.Errorf("Zipf value outside support")
		}
		if _, err := fmt.Fprintln(out, k); err != nil {
			return err
		}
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
