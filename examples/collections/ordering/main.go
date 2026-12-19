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
	input := []record{{2, "B"}, {1, "C"}, {2, "A"}}
	stable := slices.Clone(input)
	total := slices.Clone(input)
	slices.SortStableFunc(stable, byKey)
	slices.SortFunc(total, byKeyID)
	if _, err := fmt.Fprintf(w, "stable: %v total: %v\n",
		stable, total); err != nil {
		return err
	}
	i, found := slices.BinarySearchFunc(stable, 2,
		func(r record, key int) int { return cmp.Compare(r.key, key) })
	_, err := fmt.Fprintf(w, "first key 2: %d %t\n", i, found)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
