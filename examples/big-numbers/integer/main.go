package main

import (
	"fmt"
	"io"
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
	// tag::beyond-word[]
	n := new(big.Int).SetUint64(^uint64(0))
	n.Add(n, big.NewInt(2))
	_, ok := asUint64(n)
	if _, err := fmt.Fprintf(out, "n=%s fits=%t\n",
		n, ok); err != nil {
		return err
	}
	// end::beyond-word[]
	// tag::integer-combinations[]
	var c, p, root big.Int
	c.Binomial(10, 3)
	p.MulRange(2, 5)
	root.Sqrt(big.NewInt(80))
	if _, err := fmt.Fprintf(out, "choose=%s product=%s root=%s\n",
		&c, &p, &root); err != nil {
		return err
	}
	// end::integer-combinations[]
	// tag::integer-float-conversion[]
	x := new(big.Int).SetUint64(1<<53 + 1)
	f, acc := x.Float64()
	_, err := fmt.Fprintf(out, "float=%.0f accuracy=%s\n", f, acc)
	// end::integer-float-conversion[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
