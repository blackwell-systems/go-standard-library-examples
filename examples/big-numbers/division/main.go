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
	// tag::truncated-division[]
	x, y := big.NewInt(-7), big.NewInt(4)
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(x, y, r)
	check := new(big.Int).Mul(y, q)
	check.Add(check, r)
	fmt.Fprintf(w, "q=%s r=%s y*q+r=%s\n", q, r, check)
	// end::truncated-division[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
