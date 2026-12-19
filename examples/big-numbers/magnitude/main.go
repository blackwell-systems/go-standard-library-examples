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
	// tag::signed-magnitude[]
	p, n := big.NewInt(258), big.NewInt(-258)
	fmt.Fprintf(w, "positive=%x negative=%x\n", p.Bytes(), n.Bytes())
	back := new(big.Int).SetBytes(n.Bytes())
	fmt.Fprintf(w, "decoded=%s\n", back)
	// end::signed-magnitude[]
	// tag::magnitude-fill[]
	buf := []byte{255, 255, 255, 255}
	n.FillBytes(buf)
	fmt.Fprintf(w, "padded=%x\n", buf)
	// end::magnitude-fill[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
