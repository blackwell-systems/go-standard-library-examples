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
	// tag::receiver-ownership[]
	x, y := big.NewInt(7), big.NewInt(5)
	var sum big.Int
	sum.Add(x, y)
	alias := x
	copyOfX := new(big.Int).Set(x)
	x.Add(x, y)
	fmt.Fprintf(w, "sum=%s x=%s alias=%s copy=%s\n",
		&sum, x, alias, copyOfX)
	// end::receiver-ownership[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
