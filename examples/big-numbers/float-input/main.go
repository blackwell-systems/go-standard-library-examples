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
	// tag::decimal-parse[]
	decimal, _, err := big.ParseFloat("0.1", 10, 128,
		big.ToNearestEven)
	if err != nil {
		return err
	}
	binary := new(big.Float).SetPrec(128).SetFloat64(0.1)
	fmt.Fprintf(w, "text:    %.25f\n", decimal)
	fmt.Fprintf(w, "float64: %.25f\n", binary)
	// end::decimal-parse[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
