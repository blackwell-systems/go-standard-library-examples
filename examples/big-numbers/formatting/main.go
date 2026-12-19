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
	// tag::format-values[]
	n := big.NewInt(255)
	fmt.Fprintf(w, "[%d] [%#x] [%8d] [%+.4d]\n", n, n, n, n)
	f := new(big.Float).Quo(big.NewFloat(1), big.NewFloat(3))
	fmt.Fprintf(w, "[%.3f] [%10.2e] [%v]\n", f, f, f)
	fmt.Fprintf(w, "[%s] [%s]\n", f.String(), f)
	r := big.NewRat(1, 3)
	fmt.Fprintf(w, "[%v] [%s]\n", r, r.FloatString(3))
	// end::format-values[]
	// tag::scan-values[]
	for _, in := range []struct{ text, verb string }{
		{"010", "%v"}, {"010", "%d"}, {"12kg", "%d"},
	} {
		var z big.Int
		count, err := fmt.Sscanf(in.text, in.verb, &z)
		fmt.Fprintln(w, in.text, in.verb, &z, count, err)
	}
	// end::scan-values[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
