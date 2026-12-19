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
	// tag::sign-transform[]
	seven := big.NewFloat(7)
	up := new(big.Float).SetPrec(2).SetMode(big.ToPositiveInf)
	up.Neg(seven) // wrong
	fmt.Fprintln(w, "Neg:", up, up.Acc())
	up.Sub(new(big.Float), seven) // wrong
	fmt.Fprintln(w, "Sub:", up, up.Acc())

	exact := new(big.Float).Neg(seven) // keeps 53 bits
	up.Set(exact)
	fmt.Fprintln(w, "Neg, then Set:", up, up.Acc())
	// end::sign-transform[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
