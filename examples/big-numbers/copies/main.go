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
	// tag::shallow-copy[]
	x := big.NewInt(7)
	shallow := *x // unsupported: shares storage with x
	safe := new(big.Int).Set(x)
	x.SetInt64(-9)
	fmt.Fprintf(w, "x=%s shallow=%s safe=%s\n", x, &shallow, safe)
	// end::shallow-copy[]
	// tag::float-copy-policy[]
	f := new(big.Float).SetPrec(3).SetRat(big.NewRat(21, 16))
	g := new(big.Float).SetPrec(2).SetMode(big.ToPositiveInf)
	g.Set(f)
	h := new(big.Float).Copy(f)
	for _, v := range []*big.Float{f, g, h} {
		fmt.Fprintln(w, v.Text('f', 2), v.Prec(), v.Mode(), v.Acc())
	}
	// end::float-copy-policy[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
