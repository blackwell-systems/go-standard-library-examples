package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	// tag::truncated-division[]
	x, y := big.NewInt(-7), big.NewInt(4)
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(x, y, r)
	if _, err := fmt.Fprintf(out, "trunc: q=%s r=%s\n",
		q, r); err != nil {
		return err
	}
	// end::truncated-division[]
	// tag::euclidean-division[]
	q.DivMod(x, y, r)
	if _, err := fmt.Fprintf(out, "euclidean: q=%s r=%s\n",
		q, r); err != nil {
		return err
	}
	// end::euclidean-division[]
	// tag::negative-divisor[]
	y.SetInt64(-4)
	q.DivMod(x, y, r)
	if _, err := fmt.Fprintf(out, "negative divisor: q=%s r=%s\n",
		q, r); err != nil {
		return err
	}
	// end::negative-divisor[]
	// tag::divide-policies[]
	y.SetInt64(4)
	for _, policy := range []struct {
		name string
		mode big.RoundingMode
	}{
		{"trunc", big.Trunc}, {"floor", big.Floor},
		{"nearest-even", big.Round}, {"ceil", big.Ceil},
	} {
		q.Divide(x, y, r, policy.mode)
		if _, err := fmt.Fprintf(out, "%s: q=%s r=%s\n",
			policy.name, q, r); err != nil {
			return err
		}
	}
	// end::divide-policies[]
	// tag::divide-remainder-only[]
	var noQuotient *big.Int
	noQuotient.Divide(big.NewInt(7), big.NewInt(2), r, big.Round)
	_, err := fmt.Fprintf(out, "nearest-even remainder: %s\n", r)
	// end::divide-remainder-only[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
