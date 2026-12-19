package main

import (
	"bufio"
	"encoding"
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	w := bufio.NewWriter(out)
	// tag::append-text-values[]
	x := new(big.Float).SetPrec(3).SetFloat64(1.25)
	for _, v := range []encoding.TextAppender{
		big.NewInt(-256), big.NewRat(2, 1),
		big.NewRat(-3, 4), x,
	} {
		b, err := v.AppendText([]byte("value="))
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s\n", b)
	}
	// end::append-text-values[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
