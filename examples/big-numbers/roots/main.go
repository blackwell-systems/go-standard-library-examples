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
	// tag::checked-root[]
	for _, pair := range [][2]int64{{4, 7}, {3, 7}, {4, 15}} {
		x, p := big.NewInt(pair[0]), big.NewInt(pair[1])
		r := new(big.Int).ModSqrt(x, p)
		if r == nil {
			fmt.Fprintf(w, "%s mod %s: no root\n", x, p)
			continue
		}
		square := new(big.Int).Exp(r, big.NewInt(2), p)
		fmt.Fprintf(w, "%s mod %s: root=%s square=%s\n",
			x, p, r, square)
	}
	// end::checked-root[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
