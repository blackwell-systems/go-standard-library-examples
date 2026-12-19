//go:build go1.24

package main

import (
	"bytes"
	"crypto/sha3"
	"fmt"
	"io"
)

// tag::xof[]
func main() {
	p := []byte("abc")
	x := sha3.NewSHAKE128()
	x.Write(p)
	first, second := make([]byte, 16), make([]byte, 16)
	if _, err := io.ReadFull(x, first); err != nil {
		panic(err)
	}
	if _, err := io.ReadFull(x, second); err != nil {
		panic(err)
	}
	fmt.Println("same output:", bytes.Equal(append(first, second...),
		sha3.SumSHAKE128(p, 32)))
	x.Reset()
	x.Write(p)
	fmt.Println("reset restores output:", readMatches(x, p))
}

// end::xof[]

func readMatches(x io.Reader, p []byte) bool {
	out := make([]byte, 32)
	_, e := io.ReadFull(x, out)
	return e == nil && bytes.Equal(out, sha3.SumSHAKE128(p, 32))
}
