package main

import (
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
	"hash"
)

// tag::digests[]
func main() {
	p := []byte("abc")
	for _, h := range []hash.Hash{
		sha256.New224(), sha256.New(),
		sha512.New384(), sha512.New(),
		sha512.New512_224(), sha512.New512_256(),
	} {
		h.Write(p[:1])
		h.Write(p[1:])
		fmt.Printf("size=%d block=%d\n", h.Size(), h.BlockSize())
		d := h.Sum(nil)
		for len(d) > 32 {
			fmt.Printf("%x\n", d[:32])
			d = d[32:]
		}
		fmt.Printf("%x\n", d)
	}
}

// end::digests[]
