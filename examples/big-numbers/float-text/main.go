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
	// tag::text-formats[]
	x := new(big.Float).SetPrec(4).SetFloat64(2.5)
	for _, format := range []byte("efgxpb") {
		fmt.Fprintf(w, "%c %s\n", format, x.Text(format, 3))
	}
	// end::text-formats[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
