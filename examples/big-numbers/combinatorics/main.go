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
	// tag::integer-combinations[]
	var c, p, root big.Int
	c.Binomial(10, 3)
	p.MulRange(1, 25)
	root.Sqrt(big.NewInt(80))
	fmt.Fprintf(w, "choose=%s\nfactorial=%s\nroot=%s\n",
		&c, &p, &root)
	// end::integer-combinations[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
