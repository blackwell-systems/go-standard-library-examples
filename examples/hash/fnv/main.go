package main

import (
	"fmt"
	"hash"
	"hash/fnv"
)

// tag::variants[]
func main() {
	for _, h := range []hash.Hash{fnv.New32(), fnv.New32a(),
		fnv.New64(), fnv.New64a(), fnv.New128(), fnv.New128a()} {
		h.Write([]byte("hello"))
		fmt.Printf("%d bits: %x\n", 8*h.Size(), h.Sum(nil))
	}
}

// end::variants[]
