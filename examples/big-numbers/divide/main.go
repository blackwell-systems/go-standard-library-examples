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
	// tag::divide-policies[]
	x, y := big.NewInt(-7), big.NewInt(4)
	q, r := new(big.Int), new(big.Int)
	for _, policy := range []struct {
		name string
		mode big.RoundingMode
	}{
		{"Trunc", big.Trunc}, {"Floor", big.Floor},
		{"Round", big.Round}, {"Ceil", big.Ceil},
	} {
		q.Divide(x, y, r, policy.mode)
		fmt.Fprintf(w, "%s: q=%s r=%s\n", policy.name, q, r)
	}
	// end::divide-policies[]
	// tag::divide-remainder-only[]
	var noQuotient *big.Int
	noQuotient.Divide(big.NewInt(7), big.NewInt(2), r, big.Round)
	fmt.Fprintf(w, "7/2, Round, remainder only: %s\n", r)
	// end::divide-remainder-only[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
