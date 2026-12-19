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
	// tag::rational-spelling[]
	for _, s := range []string{
		"2/6", "0.125", "1e-3", "010", "010/1", "0.5/2", "1/0",
	} {
		r, ok := new(big.Rat).SetString(s)
		if !ok {
			fmt.Fprintf(w, "%q: invalid\n", s)
			continue
		}
		fmt.Fprintf(w, "%q: %s\n", s, r)
	}
	// end::rational-spelling[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
