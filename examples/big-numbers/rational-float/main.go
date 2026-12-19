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
	// tag::checked-rational-float[]
	for _, shift := range []uint{3, 1075, 1076} {
		d := new(big.Int).Lsh(big.NewInt(1), shift)
		r := new(big.Rat).SetFrac(big.NewInt(1), d)
		f, exact := r.Float64()
		equal := new(big.Rat).SetFloat64(f).Cmp(r) == 0
		fmt.Fprintf(w, "1/2^%d: %v exact=%t equal=%t\n",
			shift, f, exact, equal)
	}
	// end::checked-rational-float[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
