package main

import (
	"fmt"
	"index/suffixarray"
	"io"
	"os"
	"slices"
)

// tag::owned-index[]
func run(w io.Writer) error {
	source := []byte("banana")
	index := suffixarray.New(slices.Clone(source))
	positions := index.Lookup([]byte("ana"), -1)
	slices.Sort(positions)
	_, err := fmt.Fprintf(w, "ana=%v missing=%t\n",
		positions, index.Lookup([]byte("pear"), -1) == nil)
	return err
}

// end::owned-index[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
