package main

import (
	"fmt"
	"hash/maphash"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::seed[]
	seed := maphash.MakeSeed()
	var h maphash.Hash
	h.SetSeed(seed)
	h.WriteString("hel")
	h.WriteByte('l')
	h.Write([]byte("o"))
	fmt.Fprintln(w, "same input:",
		h.Sum64() == maphash.String(seed, "hello"))
	h.Reset()
	fmt.Fprintln(w, "seed kept by Reset:", h.Seed() == seed)
	fmt.Fprintln(w, "input discarded:",
		h.Sum64() == maphash.Bytes(seed, nil))
	// end::seed[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
