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
	// tag::double-rounding[]
	x := big.NewRat(37, 32)
	direct := new(big.Float).SetPrec(3).SetRat(x)
	staged := new(big.Float).SetPrec(4).SetRat(x)
	staged.SetPrec(3)
	fmt.Fprintf(w, "direct=%.2f staged=%.2f\n", direct, staged)
	// end::double-rounding[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
