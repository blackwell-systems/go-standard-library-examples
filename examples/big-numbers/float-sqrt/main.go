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
	// tag::sqrt-mode[]
	x := big.NewFloat(3)
	z := new(big.Float).SetPrec(10).SetMode(big.ToZero)
	z.Sqrt(x)
	fmt.Fprintln(w, z.Text('f', 9), z.Mode())

	root := new(big.Float).Sqrt(x) // 53 bits
	z.SetMode(big.ToZero).Set(root)
	fmt.Fprintln(w, z.Text('f', 9), z.Mode())
	// end::sqrt-mode[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
