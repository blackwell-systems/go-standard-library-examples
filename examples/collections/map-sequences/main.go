package main

import (
	"fmt"
	"io"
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

func run(w io.Writer) error {
	// tag::sorted-keys[]
	collected := maps.Collect(entries)
	for _, key := range slices.Sorted(maps.Keys(collected)) {
		fmt.Fprintf(w, "%s=%d\n", key, collected[key])
	}

	existing := map[string]int{"b": 8, "c": 9}
	maps.Insert(existing, entries)
	fmt.Fprintf(w, "after Insert: %v\n", existing)
	// end::sorted-keys[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
