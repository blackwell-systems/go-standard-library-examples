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
	// tag::division-alias[]
	x, y := big.NewInt(7), big.NewInt(3)
	q, r := new(big.Int).Divide(x, y, new(big.Int), big.Round)
	fmt.Fprintf(w, "separate: q=%s r=%s\n", q, r)
	q, r = new(big.Int).Divide(x, y, y, big.Round) // wrong
	fmt.Fprintf(w, "r is y:   q=%s r=%s\n", q, r)

	x, y = big.NewInt(-7), big.NewInt(2)
	q, m := new(big.Int).DivMod(x, y, new(big.Int))
	fmt.Fprintf(w, "separate: q=%s m=%s\n", q, m)
	q, m = new(big.Int).DivMod(x, y, y) // wrong
	fmt.Fprintf(w, "m is y:   q=%s m=%s\n", q, m)
	// end::division-alias[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
