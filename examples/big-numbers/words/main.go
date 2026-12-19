package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	// tag::signed-magnitude[]
	p, n := big.NewInt(258), big.NewInt(-258)
	if _, err := fmt.Fprintf(out, "positive=%x negative=%x\n",
		p.Bytes(), n.Bytes()); err != nil {
		return err
	}
	// end::signed-magnitude[]
	// tag::arithmetic-shift[]
	shifted := new(big.Int).Rsh(big.NewInt(-5), 1)
	if _, err := fmt.Fprintf(out, "-5 >> 1 = %s\n",
		shifted); err != nil {
		return err
	}
	// end::arithmetic-shift[]
	// tag::word-view[]
	x := new(big.Int).SetBits([]big.Word{5})
	independent := new(big.Int).Set(x)
	x.Bits()[0] = 7
	if _, err := fmt.Fprintf(out, "view=%s copy=%s\n",
		x, independent); err != nil {
		return err
	}
	// end::word-view[]
	// tag::magnitude-fill[]
	buf := []byte{255, 255, 255, 255}
	n.FillBytes(buf)
	_, err := fmt.Fprintf(out, "padded magnitude=%x\n", buf)
	// end::magnitude-fill[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
