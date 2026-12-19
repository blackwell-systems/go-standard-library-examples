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
	// tag::integer-float-conversion[]
	x := new(big.Int).SetUint64(1<<53 + 1)
	for range 3 {
		f, acc := x.Float64()
		fmt.Fprintf(w, "%s -> %.0f %s\n", x, f, acc)
		x.Add(x, big.NewInt(1))
	}
	// end::integer-float-conversion[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
