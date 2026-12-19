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
	// tag::integer-conversion[]
	v := big.NewFloat(-2.75)
	i, acc := v.Int(nil)
	r, _ := v.Rat(nil)
	fmt.Fprintf(w, "integer=%s %s rational=%s\n", i, acc, r)
	// end::integer-conversion[]
	// tag::native-conversion[]
	for _, x := range []float64{2.75, -1, 1e30} {
		f := big.NewFloat(x)
		s, sAcc := f.Int64()
		u, uAcc := f.Uint64()
		fmt.Fprintf(w, "%g: %d %s, %d %s\n", x, s, sAcc, u, uAcc)
	}
	// end::native-conversion[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
