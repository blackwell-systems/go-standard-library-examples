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
	// tag::negative-power[]
	base, m := big.NewInt(-2), big.NewInt(5)
	residue := new(big.Int).Mod(base, m)
	for _, b := range []*big.Int{base, residue} {
		inv := new(big.Int).Exp(b, big.NewInt(-1), m)
		check := new(big.Int).Mul(base, inv)
		check.Mod(check, m)
		fmt.Fprintf(w, "Exp(%s, -1, 5)=%s, -2*%s mod 5=%s\n",
			b, inv, inv, check)
	}
	// end::negative-power[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
