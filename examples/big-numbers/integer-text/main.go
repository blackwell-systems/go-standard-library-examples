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
	// tag::integer-spelling[]
	for _, s := range []string{"0x1_00", "010", "256"} {
		prefixed, _ := new(big.Int).SetString(s, 0)
		decimal, _ := new(big.Int).SetString(s, 10)
		fmt.Fprintf(w, "%q: base 0=%v base 10=%v\n",
			s, prefixed, decimal)
	}
	// end::integer-spelling[]
	// tag::append-integer[]
	n := big.NewInt(256)
	line := n.Append([]byte("value=0x"), 16)
	fmt.Fprintf(w, "%s\n", line)
	// end::append-integer[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
