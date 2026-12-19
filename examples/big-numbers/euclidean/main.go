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
	// tag::euclidean-division[]
	x := big.NewInt(-7)
	for _, d := range []int64{4, -4} {
		y := big.NewInt(d)
		q, m := new(big.Int).DivMod(x, y, new(big.Int))
		fmt.Fprintf(w, "%s / %s: q=%s m=%s\n", x, y, q, m)
	}
	// end::euclidean-division[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
