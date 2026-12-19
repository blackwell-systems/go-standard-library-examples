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
	// tag::rational-parts[]
	r := big.NewRat(3, 4)
	num := r.Num()
	saved := new(big.Int).Set(r.Num())
	r.Add(r, big.NewRat(1, 2))
	fmt.Fprintf(w, "r=%s num=%s saved=%s\n", r, num, saved)

	var zero big.Rat
	zero.Denom().SetInt64(5) // changes a temporary Int
	fmt.Fprintf(w, "zero=%s\n", &zero)
	// end::rational-parts[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
