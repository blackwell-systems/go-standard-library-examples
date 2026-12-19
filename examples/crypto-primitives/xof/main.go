//go:build go1.24

package main

import (
	"crypto/sha3"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::xof[]
	p := []byte("abc")
	out := make([]byte, 16)

	x := sha3.NewSHAKE128()
	x.Write(p)
	for range 2 {
		if _, err := io.ReadFull(x, out); err != nil {
			return err
		}
		fmt.Fprintf(w, "read  %x\n", out)
	}
	fmt.Fprintf(w, "whole %x\n", sha3.SumSHAKE128(p, 32))

	x.Reset()
	x.Write(p)
	if _, err := io.ReadFull(x, out); err != nil {
		return err
	}
	fmt.Fprintf(w, "reset %x\n", out)

	c := sha3.NewCSHAKE128(nil, []byte("example label"))
	c.Write(p)
	if _, err := io.ReadFull(c, out); err != nil {
		return err
	}
	fmt.Fprintf(w, "label %x\n", out)
	// end::xof[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
