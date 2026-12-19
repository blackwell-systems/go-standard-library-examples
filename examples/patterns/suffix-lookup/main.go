package main

import (
	"fmt"
	"index/suffixarray"
	"io"
	"os"
	"slices"
)

func run(w io.Writer) error {
	// tag::owned-index[]
	source := []byte("banana")
	index := suffixarray.New(slices.Clone(source))
	copy(source, "cherry")

	positions := index.Lookup([]byte("ana"), -1)
	slices.Sort(positions)
	fmt.Fprintf(w, "ana=%v one=%v missing=%t\n", positions,
		index.Lookup([]byte("ana"), 1),
		index.Lookup([]byte("pear"), -1) == nil)
	// end::owned-index[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
