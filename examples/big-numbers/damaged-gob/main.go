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
	// tag::damaged-payload[]
	number, err := big.NewInt(-12345).GobEncode()
	if err != nil {
		return err
	}
	var n big.Int
	err = n.GobDecode(number[:len(number)-1])
	fmt.Fprintf(w, "integer: %s, error=%t\n", &n, err != nil)

	value, err := big.NewFloat(1.25).GobEncode()
	if err != nil {
		return err
	}
	f := big.NewFloat(7)
	err = f.GobDecode(value[:len(value)-1])
	fmt.Fprintf(w, "float: %v, error=%t\n", f, err != nil)

	err = f.GobDecode(nil)
	fmt.Fprintf(w, "empty: %v %d, error=%t\n", f, f.Prec(), err != nil)
	// end::damaged-payload[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
