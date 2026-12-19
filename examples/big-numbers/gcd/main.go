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
	// tag::bezout-identity[]
	a, b := big.NewInt(30), big.NewInt(18)
	var u, v big.Int
	g := new(big.Int).GCD(&u, &v, a, b)
	sum := new(big.Int).Mul(a, &u)
	sum.Add(sum, new(big.Int).Mul(b, &v))
	fmt.Fprintf(w, "gcd=%s a*u+b*v=%s\n", g, sum)
	// end::bezout-identity[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
