package main

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
)

// tag::records[]
type record struct {
	key int
	id  string
}

func byKey(a, b record) int {
	return cmp.Compare(a.key, b.key)
}

func byKeyID(a, b record) int {
	if n := byKey(a, b); n != 0 {
		return n
	}
	return cmp.Compare(a.id, b.id)
}

// end::records[]

func run(w io.Writer) error {
	// tag::sort-records[]
	input := []record{{2, "B"}, {1, "C"}, {2, "A"}}
	stable := slices.Clone(input)
	slices.SortStableFunc(stable, byKey)
	total := slices.Clone(input)
	slices.SortFunc(total, byKeyID)
	fmt.Fprintf(w, "stable by key: %v\n", stable)
	fmt.Fprintf(w, "by key and ID: %v\n", total)

	low, high := int8(-128), int8(1)
	fmt.Fprintf(w, "subtraction: %d cmp.Compare: %d\n",
		low-high, cmp.Compare(low, high))
	// end::sort-records[]

	// tag::search-records[]
	i, found := slices.BinarySearchFunc(stable, 2,
		func(r record, key int) int { return cmp.Compare(r.key, key) })
	fmt.Fprintf(w, "first key 2: %d %t\n", i, found)

	i, found = slices.BinarySearch([]int{3, 1, 2}, 1)
	fmt.Fprintf(w, "unsorted input: %d %t\n", i, found)
	// end::search-records[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
