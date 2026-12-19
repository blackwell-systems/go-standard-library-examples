package main

import (
	"fmt"
	"io"
	"iter"
	"maps"
	"os"
	"slices"
)

// tag::entries[]
func entries(yield func(string, int) bool) {
	if !yield("b", 1) || !yield("a", 2) {
		return
	}
	yield("b", 3)
}

// end::entries[]

// tag::sorted-keys[]
func keys(m map[string]int) []string {
	return slices.Sorted(maps.Keys(m))
}

// end::sorted-keys[]

func run(w io.Writer) error {
	m := maps.Collect(iter.Seq2[string, int](entries))
	_, err := fmt.Fprintf(w, "keys: %v a=%d b=%d\n",
		keys(m), m["a"], m["b"])
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
