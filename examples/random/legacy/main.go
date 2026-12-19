package main

import (
	"fmt"
	"io"
	"math/rand"
	"os"
)

func run(out io.Writer) error {
	// tag::legacy-local[]
	a := rand.New(rand.NewSource(7))
	b := rand.New(rand.NewSource(7))
	for i := 0; i < 3; i++ {
		x, y := a.Intn(10), b.Intn(10)
		if _, err := fmt.Fprintf(out, "%d %d\n", x, y); err != nil {
			return err
		}
	}
	// end::legacy-local[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
