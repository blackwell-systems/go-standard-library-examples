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
	// tag::receiver-precision[]
	a, b := big.NewFloat(1), big.NewFloat(0.125)
	z := new(big.Float).SetPrec(3)
	z.Add(a, b)
	fmt.Fprintf(w, "sum=%s accuracy=%s\n", z.Text('f', 3), z.Acc())
	// end::receiver-precision[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
