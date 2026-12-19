package main

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
)

// tag::indexed[]
type descending []int

func (d descending) Len() int           { return len(d) }
func (d descending) Less(i, j int) bool { return d[i] > d[j] }
func (d descending) Swap(i, j int)      { d[i], d[j] = d[j], d[i] }

// end::indexed[]

// tag::search-directions[]
func locate(x []int, target int) (int, bool, int, bool) {
	i, found := sort.Find(len(x),
		func(i int) int { return cmp.Compare(target, x[i]) })
	j, exists := slices.BinarySearchFunc(x, target, cmp.Compare[int])
	return i, found, j, exists
}

// end::search-directions[]

func run(w io.Writer) error {
	x := descending{1, 3, 2}
	sort.Sort(x)
	if _, err := fmt.Fprintf(w, "descending: %v\n", x); err != nil {
		return err
	}
	i, found, j, exists := locate([]int{1, 3, 3, 5}, 3)
	_, err := fmt.Fprintf(w, "Find=%d %t BinarySearchFunc=%d %t\n",
		i, found, j, exists)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
