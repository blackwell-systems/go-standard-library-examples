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
	// tag::shortest-round-trip[]
	for _, c := range []struct {
		prec uint
		exp  int
	}{{4, -3}, {53, -24}} {
		v := new(big.Float).SetMantExp(big.NewFloat(1), c.exp)
		v.SetPrec(c.prec)
		for _, format := range []byte("gx") {
			s := v.Text(format, -1)
			back, _, err := big.ParseFloat(s, 0, c.prec, v.Mode())
			if err != nil {
				return err
			}
			fmt.Fprintf(w, "2^%d: %s equal=%t\n",
				c.exp, s, back.Cmp(v) == 0)
		}
	}
	// end::shortest-round-trip[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
