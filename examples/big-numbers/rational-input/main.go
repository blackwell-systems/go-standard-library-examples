package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	w := bufio.NewWriter(out)
	// tag::decimal-source[]
	decimal, ok := new(big.Rat).SetString("0.1")
	if !ok {
		return errors.New("invalid number")
	}
	binary := new(big.Rat).SetFloat64(0.1)
	fmt.Fprintf(w, "text:    %s\nfloat64: %s\n", decimal, binary)
	fmt.Fprintln(w, binary.Cmp(decimal))
	// end::decimal-source[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
