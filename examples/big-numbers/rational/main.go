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
	// tag::exact-fraction[]
	a, b := big.NewRat(1, 3), big.NewRat(2, 12)
	sum := new(big.Rat).Add(a, b)
	fmt.Fprintf(w, "%s + %s = %s\n", a, b, sum)
	// end::exact-fraction[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
