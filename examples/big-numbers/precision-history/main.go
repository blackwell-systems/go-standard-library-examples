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
	// tag::precision-history[]
	f := new(big.Float).SetPrec(4).SetRat(big.NewRat(7, 6))
	fmt.Fprintln(w, f.Text('f', 6), f.Prec(), f.Acc())
	f.SetPrec(12)
	fmt.Fprintln(w, f.Text('f', 6), f.Prec(), f.Acc())
	f.SetRat(big.NewRat(7, 6))
	fmt.Fprintln(w, f.Text('f', 6), f.Prec(), f.Acc())
	// end::precision-history[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
