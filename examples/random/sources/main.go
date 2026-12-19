package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"
)

func run(out io.Writer) error {
	// tag::pcg-seeded[]
	p := rand.NewPCG(7, 11)
	for i := 0; i < 3; i++ {
		if _, err := fmt.Fprintf(out, "%016x\n",
			p.Uint64()); err != nil {
			return err
		}
	}
	// end::pcg-seeded[]
	// tag::shared-source[]
	p.Seed(7, 11)
	a, b := rand.New(p), rand.New(p)
	if _, err := fmt.Fprintf(out, "shared: %016x %016x\n",
		a.Uint64(), b.Uint64()); err != nil {
		return err
	}
	// end::shared-source[]
	// tag::chacha-seeded[]
	seed := [32]byte{1}
	c := rand.NewChaCha8(seed)
	first := c.Uint64()
	c.Seed(seed)
	_, err := fmt.Fprintf(out, "reset matches: %t\n",
		c.Uint64() == first)
	// end::chacha-seeded[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
