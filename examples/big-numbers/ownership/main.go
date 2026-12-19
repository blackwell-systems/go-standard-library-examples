package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	// tag::receiver-ownership[]
	x, y := big.NewInt(7), big.NewInt(5)
	var sum big.Int
	sum.Add(x, y)
	alias := x
	copyOfX := new(big.Int).Set(x)
	x.Add(x, y)
	if _, err := fmt.Fprintf(out,
		"sum=%s alias=%s copy=%s\n", &sum, alias, copyOfX); err != nil {
		return err
	}
	// end::receiver-ownership[]
	// tag::rational-copy[]
	a := big.NewRat(1, 3)
	b := new(big.Rat).Set(a)
	a.Add(a, big.NewRat(1, 6))
	if _, err := fmt.Fprintf(out, "rat=%s copy=%s\n",
		a.RatString(), b.RatString()); err != nil {
		return err
	}
	// end::rational-copy[]
	// tag::float-copy-policy[]
	f := new(big.Float).SetPrec(3).SetRat(big.NewRat(21, 16))
	g := new(big.Float).SetPrec(2).SetMode(big.ToPositiveInf)
	g.Set(f)
	h := new(big.Float).Copy(f)
	_, err := fmt.Fprintf(out, "set=%s/%d/%s copy=%s/%d/%s\n",
		g.Text('f', 2), g.Prec(), g.Mode(),
		h.Text('f', 2), h.Prec(), h.Mode())
	// end::float-copy-policy[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
