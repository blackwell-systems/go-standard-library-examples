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
	// tag::complement-mask[]
	x := big.NewInt(5)
	not := new(big.Int).Not(x)
	mask := new(big.Int).Lsh(big.NewInt(1), 8)
	mask.Sub(mask, big.NewInt(1))
	octet := new(big.Int).And(not, mask)
	fmt.Fprintf(w, "not=%s octet=%s %08b\n", not, octet, octet)
	fmt.Fprintln(w, not.Bit(0), not.Bit(1), not.Bit(1000))
	// end::complement-mask[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
