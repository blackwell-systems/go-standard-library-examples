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
	// tag::word-view[]
	x := new(big.Int).SetBits([]big.Word{5})
	independent := new(big.Int).Set(x)
	x.Bits()[0] = 7
	fmt.Fprintf(w, "x=%s copy=%s\n", x, independent)
	// end::word-view[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
