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
	// tag::modular-power[]
	power := new(big.Int).Exp(big.NewInt(3), big.NewInt(4),
		big.NewInt(7))
	fmt.Fprintf(w, "3^4 mod 7=%s\n", power)
	// end::modular-power[]
	// tag::inverse-admission[]
	z := big.NewInt(99)
	for _, pair := range [][2]int64{{3, 11}, {2, 4}} {
		a, m := big.NewInt(pair[0]), big.NewInt(pair[1])
		inv := z.ModInverse(a, m)
		fmt.Fprintf(w, "inverse of %s mod %s=%v, z=%s\n",
			a, m, inv, z)
	}
	// end::inverse-admission[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
