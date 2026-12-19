package main

import (
	"fmt"
	"hash/maphash"
)

// tag::seed[]
func main() {
	seed := maphash.MakeSeed()
	var h maphash.Hash
	h.SetSeed(seed)
	h.WriteString("hel")
	h.WriteByte('l')
	h.WriteString("o")
	fmt.Println("same input:",
		h.Sum64() == maphash.String(seed, "hello"))
	h.Reset()
	fmt.Println("seed retained:", h.Seed() == seed)
	fmt.Println("empty state:",
		h.Sum64() == maphash.Bytes(seed, nil))
}

// end::seed[]
