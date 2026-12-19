package main

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	w := bufio.NewWriter(out)
	// tag::arithmetic-shift[]
	x := big.NewInt(-5)
	shifted := new(big.Int).Rsh(x, 1)
	quotient := new(big.Int).Quo(x, big.NewInt(2))
	fmt.Fprintf(w, "-5 >> 1 = %s, -5 / 2 = %s\n", shifted, quotient)
	// end::arithmetic-shift[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
