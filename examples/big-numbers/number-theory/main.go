package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	// tag::modular-power[]
	x, m := big.NewInt(3), big.NewInt(7)
	p := new(big.Int).Exp(x, big.NewInt(4), m)
	if _, err := fmt.Fprintf(out, "3^4 mod 7=%s\n", p); err != nil {
		return err
	}
	// end::modular-power[]
	// tag::inverse-admission[]
	for _, pair := range [][2]int64{{3, 11}, {2, 4}} {
		a, m := big.NewInt(pair[0]), big.NewInt(pair[1])
		inv := new(big.Int).ModInverse(a, m)
		if _, err := fmt.Fprintf(out, "inverse of %s mod %s=%v\n",
			a, m, inv); err != nil {
			return err
		}
	}
	// end::inverse-admission[]
	// tag::bezout-identity[]
	a, b := big.NewInt(30), big.NewInt(18)
	var u, v big.Int
	g := new(big.Int).GCD(&u, &v, a, b)
	check := new(big.Int).Mul(a, &u)
	check.Add(check, new(big.Int).Mul(b, &v))
	_, err := fmt.Fprintf(out, "gcd=%s identity=%t\n",
		g, check.Cmp(g) == 0)
	// end::bezout-identity[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
