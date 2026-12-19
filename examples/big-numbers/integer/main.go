package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
)

// tag::checked-narrowing[]
func asUint64(x *big.Int) (uint64, bool) {
	if !x.IsUint64() {
		return 0, false
	}
	return x.Uint64(), true
}

// end::checked-narrowing[]

func run(out io.Writer) error {
	w := bufio.NewWriter(out)
	// tag::beyond-word[]
	n := new(big.Int).SetUint64(math.MaxUint64)
	v, ok := asUint64(n)
	fmt.Fprintln(w, v, ok)
	n.Add(n, big.NewInt(2))
	v, ok = asUint64(n)
	fmt.Fprintln(w, n, n.BitLen(), v, ok)
	// end::beyond-word[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
